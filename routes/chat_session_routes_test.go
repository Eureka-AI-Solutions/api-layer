package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dimmig/api/handlers"
	"github.com/gin-gonic/gin"
)

// the static discovery route next to /:chat_session_id must not make gin panic at registration
func TestChatSessionRoutesRegister(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	ChatSessionRoutes(r.Group("/chat"), handlers.NewChatSessionHandler(nil, nil))

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/chat/answer-controls", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /chat/answer-controls: want 200, got %d", rec.Code)
	}
}
