package handlers

import (
	"encoding/json"
	"github.com/dimmig/api/internal/sse"
	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/services/service_interfaces"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ServiceHandler struct {
	chatMessageService    service_interfaces.ChatMessageServiceInterface
	chatSessionService    service_interfaces.ChatSessionServiceInterface
	sourceCitationService service_interfaces.SourceCitationServiceInterface
	documentService       service_interfaces.DocumentServiceInterface
}

func NewServiceHandler(
	chatMessageService service_interfaces.ChatMessageServiceInterface,
	chatSessionService service_interfaces.ChatSessionServiceInterface,
	sourceCitationService service_interfaces.SourceCitationServiceInterface,
	documentService service_interfaces.DocumentServiceInterface,
) *ServiceHandler {
	return &ServiceHandler{
		chatMessageService:    chatMessageService,
		chatSessionService:    chatSessionService,
		sourceCitationService: sourceCitationService,
		documentService:       documentService,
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

	if payload.Error != "" {
		sse.Manager.Broadcast(payload.MessageID, sse.StreamMessage{
			Type:    "error",
			Content: payload.Error,
		})
	} else if payload.Done {
		sse.Manager.Broadcast(payload.MessageID, sse.StreamMessage{
			Type:    "done",
			Content: payload.MessageID,
		})
	} else if payload.Step != "" {
		sse.Manager.Broadcast(payload.MessageID, sse.StreamMessage{
			Type:    "step",
			Content: payload.Step,
		})
	} else if payload.Chunk != "" {
		sse.Manager.Broadcast(payload.MessageID, sse.StreamMessage{
			Type:    "chunk",
			Content: payload.Chunk,
		})
	}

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
