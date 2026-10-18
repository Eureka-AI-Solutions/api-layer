package handlers

import (
	"encoding/json"
	"errors"

	"github.com/dimmig/api/internal/sse"
	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/services"
	"github.com/dimmig/api/services/service_interfaces"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ServiceHandler struct {
	chatMessageService    service_interfaces.ChatMessageServiceInterface
	chatSessionService    service_interfaces.ChatSessionServiceInterface
	sourceCitationService service_interfaces.SourceCitationServiceInterface
	documentService       service_interfaces.DocumentServiceInterface
	quizService           service_interfaces.QuizServiceInterface
}

func NewServiceHandler(
	chatMessageService service_interfaces.ChatMessageServiceInterface,
	chatSessionService service_interfaces.ChatSessionServiceInterface,
	sourceCitationService service_interfaces.SourceCitationServiceInterface,
	documentService service_interfaces.DocumentServiceInterface,
	quizService service_interfaces.QuizServiceInterface,
) *ServiceHandler {
	return &ServiceHandler{
		chatMessageService:    chatMessageService,
		chatSessionService:    chatSessionService,
		sourceCitationService: sourceCitationService,
		documentService:       documentService,
		quizService:           quizService,
	}
}

func (h *ServiceHandler) ReceiveStreamChunk(g *gin.Context) {
	service := g.GetString("service")
	if service != "ai-layer" {
		g.JSON(401, gin.H{"error": "unauthorized"})
		return
	}

	var payload requests.StreamChunkPayload

	if err := g.ShouldBindJSON(&payload); err != nil {
		g.JSON(400, gin.H{"error": "invalid payload"})
		return
	}

	var msg sse.StreamMessage
	switch {
	case payload.Error != "":
		msg = sse.StreamMessage{Type: "error", Content: payload.Error}
	case payload.Done:
		msg = sse.StreamMessage{Type: "done", Content: payload.MessageID}
	case payload.Step != "":
		msg = sse.StreamMessage{Type: "step", Content: payload.Step}
	case payload.Chunk != "":
		msg = sse.StreamMessage{Type: "chunk", Content: payload.Chunk}
	default:
		g.JSON(200, gin.H{"status": "ok"})
		return
	}
	sse.Manager.Track(payload.SessionID, payload.MessageID, msg)
	sse.Manager.Broadcast(payload.MessageID, msg)

	g.JSON(200, gin.H{"status": "ok"})
}

func (h *ServiceHandler) ReceiveCompleteMessage(g *gin.Context) {
	service := g.GetString("service")
	if service != "ai-layer" {
		g.JSON(401, gin.H{"error": "unauthorized"})
		return
	}

	var payload requests.AddChatMessageRequest
	if err := g.ShouldBindJSON(&payload); err != nil {
		g.JSON(400, gin.H{"error": "invalid request payload"})
		return
	}

	response, err := h.chatMessageService.CreateChatMessage(g.Request.Context(), &payload)
	if err != nil {
		g.JSON(500, gin.H{"error": "failed to save message"})
		return
	}

	// Return message with ID for citation linking
	g.JSON(201, response.Message)
}

func (h *ServiceHandler) CreateCitations(g *gin.Context) {
	service := g.GetString("service")
	if service != "ai-layer" {
		g.JSON(401, gin.H{"error": "unauthorized"})
		return
	}

	var payload requests.CreateCitationsRequest
	if err := g.ShouldBindJSON(&payload); err != nil {
		g.JSON(400, gin.H{"error": "invalid request payload"})
		return
	}

	err := h.sourceCitationService.CreateCitations(g.Request.Context(), &payload)
	if err != nil {
		g.JSON(500, gin.H{"error": "failed to save citations"})
		return
	}

	g.JSON(201, gin.H{"status": "ok"})
}

func (h *ServiceHandler) GetChatSession(g *gin.Context) {
	service := g.GetString("service")
	if service != "ai-layer" {
		g.JSON(401, gin.H{"error": "unauthorized"})
		return
	}
	chatSessionID := g.Param("chat_session_id")
	if chatSessionID == "" {
		g.JSON(400, gin.H{"error": "chat session id is required"})
		return
	}

	chatSession, err := h.chatSessionService.GetChatSession(g.Request.Context(), chatSessionID)
	if err != nil {
		g.JSON(500, gin.H{"error": "failed to retrieve chat session"})
		return
	}

	g.JSON(200, chatSession)
}

func (h *ServiceHandler) UpdateChatTitle(g *gin.Context) {
	service := g.GetString("service")
	if service != "ai-layer" {
		g.JSON(401, gin.H{"error": "unauthorized"})
		return
	}

	chatSessionID := g.Param("chat_session_id")
	if chatSessionID == "" {
		g.JSON(400, gin.H{"error": "chat session id is required"})
		return
	}

	var payload requests.UpdateChatSessionTitleRequest
	if err := g.ShouldBindJSON(&payload); err != nil {
		g.JSON(400, gin.H{"error": "invalid request payload"})
		return
	}

	err := h.chatSessionService.UpdateChatSessionTitle(g.Request.Context(), chatSessionID, payload.Title)
	if err != nil {
		g.JSON(500, gin.H{"error": "failed to update chat session title"})
		return
	}

	sse.Manager.Broadcast(chatSessionID, sse.StreamMessage{
		Type:    "title_update",
		Content: payload.Title,
	})

	g.JSON(200, gin.H{"status": "ok"})
}

func (h *ServiceHandler) UpdateDocumentStatus(g *gin.Context) {
	service := g.GetString("service")
	if service != "ai-layer" {
		g.JSON(401, gin.H{"error": "unauthorized"})
		return
	}

	var payload requests.UpdateDocumentStatusRequest
	if err := g.ShouldBindJSON(&payload); err != nil {
		g.JSON(400, gin.H{"error": "invalid request payload"})
		return
	}

	// Get document to find user ID
	doc, err := h.documentService.GetDocumentDetails(g.Request.Context(), payload.DocumentID)
	if err != nil {
		g.JSON(404, gin.H{"error": "document not found"})
		return
	}

	status := models.DocumentStatus(payload.Status)
	err = h.documentService.UpdateDocumentStatus(g.Request.Context(), payload.DocumentID, status, payload.Progress)
	if err != nil {
		g.JSON(500, gin.H{"error": "failed to update document status"})
		return
	}

	// Broadcast status update via SSE to user's channel
	statusData := map[string]interface{}{
		"documentId": payload.DocumentID,
		"status":     payload.Status,
		"progress":   payload.Progress,
	}
	statusJSON, _ := json.Marshal(statusData)
	sse.Manager.Broadcast("user-docs:"+doc.UserID.String(), sse.StreamMessage{
		Type:    "status",
		Content: string(statusJSON),
	})

	g.JSON(200, gin.H{"status": "ok"})
}

// SaveDocumentContent stores the text the AI layer extracted while ingesting a
// document, so citation offsets have something to point into.
func (h *ServiceHandler) SaveDocumentContent(g *gin.Context) {
	service := g.GetString("service")
	if service != "ai-layer" {
		g.JSON(401, gin.H{"error": "unauthorized"})
		return
	}

	var payload requests.SaveDocumentContentRequest
	if err := g.ShouldBindJSON(&payload); err != nil {
		g.JSON(400, gin.H{"error": "invalid request payload"})
		return
	}

	if err := h.documentService.SaveDocumentContent(g.Request.Context(), payload.DocumentID, payload.Content); err != nil {
		g.JSON(500, gin.H{"error": "failed to save document content"})
		return
	}

	g.JSON(200, gin.H{"status": "ok"})
}

// ReceiveQuizQuestions applies the AI layer's generation result and broadcasts the new status on quiz:<id>.
func (h *ServiceHandler) ReceiveQuizQuestions(g *gin.Context) {
	if g.GetString("service") != "ai-layer" {
		g.JSON(401, gin.H{"error": "unauthorized"})
		return
	}

	quizID := g.Param("id")
	if quizID == "" {
		g.JSON(400, gin.H{"error": "quiz id is required"})
		return
	}

	var payload requests.ReceiveQuizQuestionsRequest
	if err := g.ShouldBindJSON(&payload); err != nil {
		g.JSON(400, gin.H{"error": "invalid request payload"})
		return
	}

	if payload.Error != "" {
		if err := h.quizService.MarkFailed(g.Request.Context(), quizID, payload.Error); err != nil {
			writeQuizCallbackError(g, err)
			return
		}
		broadcastQuizStatus(quizID, "failed")
		g.JSON(200, gin.H{"status": "ok"})
		return
	}

	if err := h.quizService.AddQuestions(g.Request.Context(), quizID, payload.Questions); err != nil {
		writeQuizCallbackError(g, err)
		return
	}
	broadcastQuizStatus(quizID, "ready")
	g.JSON(200, gin.H{"status": "ok"})
}

func broadcastQuizStatus(quizID, status string) {
	sse.Manager.Broadcast("quiz:"+quizID, sse.StreamMessage{Type: "status", Content: status})
}

func writeQuizCallbackError(g *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrQuizNotFound):
		g.JSON(404, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrQuizValidation):
		g.JSON(400, gin.H{"error": err.Error()})
	default:
		g.JSON(500, gin.H{"error": "failed to apply quiz questions"})
	}
}

func (h *ServiceHandler) GetDocumentsByStatus(g *gin.Context) {
	if g.GetString("service") != "ai-layer" {
		g.JSON(401, gin.H{"error": "unauthorized"})
		return
	}
	status := models.DocumentStatus(g.Query("status"))
	if status == "" {
		g.JSON(400, gin.H{"error": "status is required"})
		return
	}
	documents, err := h.documentService.GetDocumentsByStatus(g.Request.Context(), status)
	if err != nil {
		g.JSON(500, gin.H{"error": "failed to retrieve documents"})
		return
	}
	g.JSON(200, documents)
}

func (h *ServiceHandler) GetUserDocuments(g *gin.Context) {
	service := g.GetString("service")
	if service != "ai-layer" {
		g.JSON(401, gin.H{"error": "unauthorized"})
		return
	}

	userIDStr := g.Param("user_id")
	if userIDStr == "" {
		g.JSON(400, gin.H{"error": "user id is required"})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		g.JSON(400, gin.H{"error": "invalid user id"})
		return
	}

	documents, err := h.documentService.GetDocumentsByUserID(g.Request.Context(), userID)
	if err != nil {
		g.JSON(500, gin.H{"error": "failed to retrieve documents"})
		return
	}

	g.JSON(200, documents)
}
