package services

import (
	"context"
	"database/sql"
	"errors"
	"github.com/dimmig/api/config"
	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/models/responses"
	"github.com/dimmig/api/models/templates"
	"github.com/dimmig/api/repo/repo_interfaces"
	"github.com/dimmig/api/services/service_interfaces"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/spf13/viper"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/api/idtoken"
	"strings"
	"time"
)

var ErrUserBlocked = errors.New("account is blocked")

type AuthService struct {
	authRepo       repo_interfaces.UserInterface
	emailService   service_interfaces.EmailServiceInterface
	jwtSecret      string
	googleClientID string
}

func NewAuthService(authRepo repo_interfaces.UserInterface, emailService service_interfaces.EmailServiceInterface) *AuthService {
	jwtSecret := viper.GetString("JWT_SECRET")
	googleClientID := viper.GetString("GOOGLE_CLIENT_ID")
	return &AuthService{authRepo: authRepo, emailService: emailService, jwtSecret: jwtSecret, googleClientID: googleClientID}
}

func (s *AuthService) Login(ctx context.Context, req *requests.LoginRequest) (*responses.LoginResponse, error) {
	user, err := s.authRepo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("invalid credentials")
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	if user.Blocked {
		return nil, ErrUserBlocked
	}

	return s.generateTokenResponse(user)
}

func (s *AuthService) GoogleLogin(ctx context.Context, req *requests.GoogleLoginRequest) (*responses.LoginResponse, error) {
	payload, err := idtoken.Validate(ctx, req.IdToken, s.googleClientID)
	if err != nil {
		return nil, errors.New("invalid Google token")
	}

	email, ok := payload.Claims["email"].(string)
	if !ok {
		return nil, errors.New("email not found in Google token")
	}

	fullName, _ := payload.Claims["name"].(string)

	user, err := s.authRepo.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			user = &models.User{
				Base: models.Base{
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				},
				ID:       uuid.New(),
				Email:    email,
				FullName: fullName,
				Password: "", // Google login doesn't require password
			}

			if err := s.authRepo.CreateUser(ctx, user); err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}

	return s.generateTokenResponse(user)
}

func (s *AuthService) SignUp(ctx context.Context, req *requests.SignUpRequest) (*responses.LoginResponse, error) {
	existingUser, err := s.authRepo.GetUserByEmail(ctx, req.Email)

	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}

	if existingUser != nil {
		return nil, errors.New("user with this email already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Base: models.Base{
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		ID:       uuid.New(),
		Email:    req.Email,
		FullName: req.FullName,
		Password: string(hashedPassword),
	}

	if err := s.authRepo.CreateUser(ctx, user); err != nil {
		return nil, err
	}

	return s.generateTokenResponse(user)
}

func (s *AuthService) SendVerificationEmail(req *requests.SignUpRequest) error {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"email":    req.Email,
		"fullName": req.FullName,
		"password": req.Password,
		"exp":      time.Now().Add(1 * time.Hour).Unix(),
	})

	tokenString, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return err
	}

	var baseURL string
	if config.GetEnv() == "local" {
		baseURL = "http://localhost:5173/verify-email"
	} else {
		baseURL = "https://yourdomain.com/verify-email"
	}

	verificationLink := baseURL + "?token=" + tokenString

	htmlBody := strings.NewReplacer(
		"{{ verificationLink }}", verificationLink,
		"{{ fullName }}", req.FullName,
	).Replace(templates.EmailVerificationTemplate)

	if err := s.emailService.SendEmail(req.Email, "Verify Your Email", htmlBody); err != nil {
		return err
	}

	return nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*responses.LoginResponse, error) {
	token, err := jwt.Parse(refreshToken, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(s.jwtSecret), nil
	})
	if err != nil || !token.Valid {
		return nil, errors.New("invalid refresh token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || claims["user_id"] == nil {
		return nil, errors.New("invalid refresh token claims")
	}

	userID, err := uuid.Parse(claims["user_id"].(string))
	if err != nil {
		return nil, errors.New("invalid user ID in token")
	}

	user, err := s.authRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if user.Blocked {
		return nil, ErrUserBlocked
	}

	return s.generateTokenResponse(user)
}

func (s *AuthService) SendResetPasswordEmail(email, fullName string) error {
	token, err := s.generateResetToken(email)
	if err != nil {
		return err
	}

	var baseURL string
	if config.GetEnv() == "local" {
		baseURL = "http://localhost:5173/reset-password"
	} else {
		baseURL = "https://yourdomain.com/reset-password"
	}

	resetLink := baseURL + "?token=" + token

	// Replace template variables
	htmlBody := strings.NewReplacer(
		"{{ resetLink }}", resetLink,
		"{{ fullName }}", fullName,
	).Replace(templates.ResetPasswordEmailTemplate)

	if err := s.emailService.SendEmail(email, "Reset Your Password", htmlBody); err != nil {
		return err
	}

	return nil
}

func (s *AuthService) ResetPassword(ctx context.Context, req *requests.ResetPasswordRequest) error {
	token, err := s.ValidateToken(req.ResetToken)
	if err != nil {
		return err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || claims["email"] == nil {
		return errors.New("invalid reset token claims")
	}

	email := claims["email"].(string)
	user, err := s.authRepo.GetUserByEmail(ctx, email)
	if err != nil {
		return err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.NewPassword)) == nil {
		return models.ErrPasswordSame
	}

	user.Password = string(hashedPassword)
	user.UpdatedAt = time.Now()

	if err := s.authRepo.UpdateUser(ctx, user); err != nil {
		return err
	}

	return nil
}

func (s *AuthService) ValidateToken(tokenString string) (*jwt.Token, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(s.jwtSecret), nil
	})
	if err != nil || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return token, nil
}

func (s *AuthService) generateResetToken(email string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"email": email,
		"exp":   time.Now().Add(10 * time.Minute).Unix(),
	})

	tokenString, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (s *AuthService) generateTokenResponse(user *models.User) (*responses.LoginResponse, error) {
	accessExpiresIn := 15 * time.Minute
	refreshExpiresIn := 30 * 24 * time.Hour

	// Accesstoken
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID.String(),
		"email":   user.Email,
		"exp":     time.Now().Add(accessExpiresIn).Unix(),
	})

	accessTokenString, err := accessToken.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return nil, err
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID.String(),
		"exp":     time.Now().Add(refreshExpiresIn).Unix(),
	})

	refreshTokenString, err := refreshToken.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return nil, err
	}

	return &responses.LoginResponse{
		Token:        accessTokenString,
		RefreshToken: refreshTokenString,
		User:         user,
		ExpiresIn:    int64(accessExpiresIn.Seconds()),
	}, nil
}
