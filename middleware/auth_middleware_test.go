package middleware

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dimmig/api/models"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/spf13/viper"
)

type stubUsers struct{ users map[uuid.UUID]*models.User }

func (s stubUsers) GetUserByEmail(context.Context, string) (*models.User, error) { return nil, nil }

func (s stubUsers) GetUserByID(_ context.Context, id uuid.UUID) (*models.User, error) {
	if u, ok := s.users[id]; ok {
		return u, nil
	}
	return nil, sql.ErrNoRows
}

func bearer(t *testing.T, id uuid.UUID) string {
	t.Helper()
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"user_id": id.String()}).SignedString([]byte(viper.GetString("JWT_SECRET")))
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return "Bearer " + tok
}

func TestAuthMiddlewareRejectsBlockedUsers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	viper.Set("JWT_SECRET", "test-secret")
	active := &models.User{ID: uuid.New()}
	blocked := &models.User{ID: uuid.New(), Blocked: true}
	users := stubUsers{users: map[uuid.UUID]*models.User{active.ID: active, blocked.ID: blocked}}

	r := gin.New()
	r.GET("/protected", AuthMiddleware(users), func(c *gin.Context) { c.Status(http.StatusOK) })

	cases := map[string]struct {
		id   uuid.UUID
		want int
	}{
		"active":  {active.ID, http.StatusOK},
		"blocked": {blocked.ID, http.StatusForbidden},
		"unknown": {uuid.New(), http.StatusUnauthorized},
	}
	for name, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", bearer(t, tc.id))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s user: want %d, got %d", name, tc.want, rec.Code)
		}
	}
}

func TestServiceAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/svc", ServiceAuthMiddleware(), func(c *gin.Context) { c.Status(http.StatusOK) })

	cases := map[string]struct {
		configured, sent string
		want             int
	}{
		"valid":                         {"worker-token", "worker-token", http.StatusOK},
		"invalid":                       {"worker-token", "wrong-token", http.StatusUnauthorized},
		"prefix":                        {"worker-token", "worker", http.StatusUnauthorized},
		"missing header":                {"worker-token", "", http.StatusUnauthorized},
		"empty configured":              {"", "", http.StatusUnauthorized},
		"empty configured, header sent": {"", "anything", http.StatusUnauthorized},
	}
	for name, tc := range cases {
		viper.Set("SERVICE_TOKEN", tc.configured)
		req := httptest.NewRequest(http.MethodGet, "/svc", nil)
		if tc.sent != "" {
			req.Header.Set("X-Service-Token", tc.sent)
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s: want %d, got %d", name, tc.want, rec.Code)
		}
	}
}
