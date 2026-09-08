package handlers

import (
	"errors"
	"fmt"

	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/models/responses"
	"github.com/dimmig/api/services"
	"github.com/dimmig/api/services/service_interfaces"
	"github.com/gin-gonic/gin"
)

type QuizExportHandler struct {
	exportService service_interfaces.QuizExportServiceInterface
}

func NewQuizExportHandler(exportService service_interfaces.QuizExportServiceInterface) *QuizExportHandler {
	return &QuizExportHandler{exportService: exportService}
}

func (h *QuizExportHandler) Download(g *gin.Context) {
	userID := g.GetString("user_id")
	if userID == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}

	quizID := g.Param("quiz_id")
	data, filename, err := h.exportService.RenderPDF(g.Request.Context(), quizID, userID, g.Query("variant"))
	if err != nil {
		writeQuizExportError(g, err)
		return
	}

	g.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	g.Data(200, "application/pdf", data)
}

func (h *QuizExportHandler) Email(g *gin.Context) {
	userID := g.GetString("user_id")
	if userID == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}

	quizID := g.Param("quiz_id")
	var payload requests.ExportQuizEmailRequest
	if err := g.ShouldBindJSON(&payload); err != nil {
		g.JSON(400, gin.H{"error": "invalid request payload"})
		return
	}

	sent, err := h.exportService.EmailPDF(g.Request.Context(), quizID, userID, payload.Variant, payload.Message, payload.Recipients)
	if err != nil {
		writeQuizExportError(g, err)
		return
	}
	g.JSON(200, responses.QuizExportEmailResponse{Sent: sent})
}

// writeQuizExportError is local to the export handler so "not ready" maps to 409
// here without disturbing writeQuizError's ErrQuizNotReady -> 400 (Submit).
func writeQuizExportError(g *gin.Context, err error) {
	var recipientErr *services.RecipientError
	switch {
	case errors.Is(err, services.ErrQuizForbidden), errors.Is(err, services.ErrQuizExportRecipientsDisabled):
		g.JSON(403, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrQuizNotFound):
		g.JSON(404, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrQuizExportNotReady):
		g.JSON(409, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrQuizExportRateLimited):
		g.JSON(429, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrQuizExportSendFailed):
		g.JSON(502, gin.H{"error": err.Error()})
	case errors.As(err, &recipientErr),
		errors.Is(err, services.ErrQuizExportBadVariant),
		errors.Is(err, services.ErrQuizExportTooManyRecipients),
		errors.Is(err, services.ErrQuizExportMessageTooLong):
		g.JSON(400, gin.H{"error": err.Error()})
	default:
		g.JSON(500, gin.H{"error": "quiz export failed"})
	}
}
