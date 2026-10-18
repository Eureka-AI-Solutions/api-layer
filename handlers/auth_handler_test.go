package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dimmig/api/models/responses"
	"github.com/dimmig/api/services"
	"github.com/dimmig/api/services/service_interfaces"
	"github.com/gin-gonic/gin"
)

type stubAuth struct {
	service_interfaces.AuthInterface
	refreshErr error
}

func (s stubAuth) Refresh(context.Context, string) (*responses.LoginResponse, error) {
	return nil, s.refreshErr
}

func refreshWith(t *testing.T, err error) int {
	t.Helper()
	gin.SetMode(gin.TestMode)
	h := NewAuthHandler(stubAuth{refreshErr: err}, nil)
	r := gin.New()
	r.POST("/refresh", h.Refresh)
	req := httptest.NewRequest(http.MethodPost, "/refresh", nil)
	req.AddCookie(&http.Cookie{Name: "refresh_token", Value: "tok"})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec.Code
}

func TestRefreshRejectsBlockedUsersWith403(t *testing.T) {
	if got := refreshWith(t, services.ErrUserBlocked); got != http.StatusForbidden {
		t.Errorf("blocked: want 403, got %d", got)
	}
}

func TestRefreshKeepsOtherFailuresAt401(t *testing.T) {
	if got := refreshWith(t, context.Canceled); got != http.StatusUnauthorized {
		t.Errorf("invalid: want 401, got %d", got)
	}
}
