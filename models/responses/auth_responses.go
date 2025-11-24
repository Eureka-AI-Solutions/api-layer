package responses

import "github.com/dimmig/api/models"

type LoginResponse struct {
	Token        string       `json:"token"`
	RefreshToken string       `json:"refreshToken"`
	User         *models.User `json:"user"`
	ExpiresIn    int64        `json:"expiresIn"`
}

type ValidateTokenResponse struct {
	IsValid bool `json:"isValid"`
}
