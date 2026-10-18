package routes

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dimmig/api/handlers"
	"github.com/dimmig/api/middleware"
	"github.com/dimmig/api/models"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/spf13/viper"
)

type fakeUserService struct{ users map[uuid.UUID]*models.User }

func (f fakeUserService) GetUserByEmail(context.Context, string) (*models.User, error) {
	return nil, nil
}

func (f fakeUserService) GetUserByID(_ context.Context, id uuid.UUID) (*models.User, error) {
	if u, ok := f.users[id]; ok {
		return u, nil
	}
	return nil, sql.ErrNoRows
}

func userJWT(t *testing.T, id uuid.UUID) string {
	t.Helper()
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"user_id": id.String()}).SignedString([]byte(viper.GetString("JWT_SECRET")))
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return tok
}

func authBoundaryRouter(users fakeUserService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	api := r.Group("/api/v1")

	users1 := api.Group("/users")
	users1.Use(middleware.AuthMiddleware(users))
	UserRoutes(users1, handlers.NewUserHandler(nil))

	docs := api.Group("/documents")
	docs.Use(middleware.AuthMiddleware(users))
	DocumentRoutes(docs, handlers.NewDocumentsHandler(nil))

	chat := api.Group("/chat")
	chat.Use(middleware.AuthMiddleware(users))
	ChatSessionRoutes(chat, handlers.NewChatSessionHandler(nil, nil))

	quizzes := api.Group("/quizzes")
	quizzes.Use(middleware.AuthMiddleware(users))
	QuizRoutes(quizzes, handlers.NewQuizHandler(nil), handlers.NewQuizExportHandler(nil))

	service := api.Group("/service")
	service.Use(middleware.ServiceAuthMiddleware())
	ServiceRoutes(service, handlers.NewServiceHandler(nil, nil, nil, nil, nil))

	admin := api.Group("/admin")
	admin.Use(middleware.AuthMiddleware(users), middleware.AdminMiddleware(users))
	AdminRoutes(admin, handlers.NewAdminHandler(nil))

	return r
}

func routesUnder(r *gin.Engine, prefix string) []gin.RouteInfo {
	var out []gin.RouteInfo
	for _, ri := range r.Routes() {
		if strings.HasPrefix(ri.Path, prefix) {
			out = append(out, ri)
		}
	}
	return out
}

func call(r *gin.Engine, ri gin.RouteInfo, header, value string) int {
	req := httptest.NewRequest(ri.Method, ri.Path, nil)
	if header != "" {
		req.Header.Set(header, value)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec.Code
}

func TestServiceRoutesAcceptOnlyTheServiceToken(t *testing.T) {
	viper.Set("JWT_SECRET", "test-secret")
	viper.Set("SERVICE_TOKEN", "worker-token")
	r := authBoundaryRouter(fakeUserService{})
	userToken := userJWT(t, uuid.New())

	serviceRoutes := routesUnder(r, "/api/v1/service/")
	if len(serviceRoutes) == 0 {
		t.Fatal("no service routes registered")
	}
	for _, ri := range serviceRoutes {
		name := ri.Method + " " + ri.Path
		for label, h := range map[string][2]string{
			"no credentials": {"", ""},
			"user jwt":       {"Authorization", "Bearer " + userToken},
			"wrong token":    {"X-Service-Token", "nope"},
		} {
			if code := call(r, ri, h[0], h[1]); code != http.StatusUnauthorized {
				t.Errorf("%s with %s: want 401, got %d", name, label, code)
			}
		}
	}
}

func TestEmptyServiceTokenConfigDoesNotOpenServiceRoutes(t *testing.T) {
	viper.Set("SERVICE_TOKEN", "")
	r := authBoundaryRouter(fakeUserService{})

	for _, ri := range routesUnder(r, "/api/v1/service/") {
		if code := call(r, ri, "X-Service-Token", ""); code != http.StatusUnauthorized {
			t.Errorf("%s %s with an empty token: want 401, got %d", ri.Method, ri.Path, code)
		}
	}
}

func TestUserAndAdminRoutesRejectTheServiceToken(t *testing.T) {
	viper.Set("JWT_SECRET", "test-secret")
	viper.Set("SERVICE_TOKEN", "worker-token")
	r := authBoundaryRouter(fakeUserService{})

	n := 0
	for _, prefix := range []string{"/api/v1/users", "/api/v1/documents", "/api/v1/chat", "/api/v1/quizzes", "/api/v1/admin"} {
		for _, ri := range routesUnder(r, prefix) {
			n++
			for label, h := range map[string][2]string{
				"no credentials": {"", ""},
				"service token":  {"X-Service-Token", "worker-token"},
				"garbage jwt":    {"Authorization", "Bearer not.a.jwt"},
			} {
				if code := call(r, ri, h[0], h[1]); code != http.StatusUnauthorized {
					t.Errorf("%s %s with %s: want 401, got %d", ri.Method, ri.Path, label, code)
				}
			}
		}
	}
	if n == 0 {
		t.Fatal("no user routes registered")
	}
}

func TestAdminRoutesRequireTheAdminRole(t *testing.T) {
	viper.Set("JWT_SECRET", "test-secret")
	admin := &models.User{ID: uuid.New(), Role: models.RoleAdmin}
	blockedAdmin := &models.User{ID: uuid.New(), Role: models.RoleAdmin, Blocked: true}
	regular := &models.User{ID: uuid.New(), Role: models.RoleUser}
	r := authBoundaryRouter(fakeUserService{users: map[uuid.UUID]*models.User{
		admin.ID: admin, blockedAdmin.ID: blockedAdmin, regular.ID: regular,
	}})

	adminRoutes := routesUnder(r, "/api/v1/admin/")
	if len(adminRoutes) == 0 {
		t.Fatal("no admin routes registered")
	}
	for _, ri := range adminRoutes {
		name := ri.Method + " " + ri.Path
		if code := call(r, ri, "Authorization", "Bearer "+userJWT(t, regular.ID)); code != http.StatusForbidden {
			t.Errorf("%s as a regular user: want 403, got %d", name, code)
		}
		if code := call(r, ri, "Authorization", "Bearer "+userJWT(t, blockedAdmin.ID)); code != http.StatusForbidden {
			t.Errorf("%s as a blocked admin: want 403, got %d", name, code)
		}
		if code := call(r, ri, "Authorization", "Bearer "+userJWT(t, uuid.New())); code != http.StatusUnauthorized && code != http.StatusForbidden {
			t.Errorf("%s as an unknown user: want 401 or 403, got %d", name, code)
		}
	}
}
