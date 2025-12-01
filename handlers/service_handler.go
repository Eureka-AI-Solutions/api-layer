package handlers

import (
	"github.com/dimmig/api/internal/sse"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/services/service_interfaces"
	"github.com/gin-gonic/gin"
)

type ServiceHandler struct {
	chatMessageService        service_interfaces.ChatMessageServiceInterface
	chatSessionService        service_interfaces.ChatSessionServiceInterface
	processedDocumentsService service_interfaces.ProcessedDocumentServiceInterface
}

func NewServiceHandler(
	chatMessageService service_interfaces.ChatMessageServiceInterface,
	chatSessionService service_interfaces.ChatSessionServiceInterface,
	processedDocumentsService service_interfaces.ProcessedDocumentServiceInterface,
) *ServiceHandler {
	return &ServiceHandler{
		chatMessageService:        chatMessageService,
		chatSessionService:        chatSessionService,
		processedDocumentsService: processedDocumentsService,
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

	if payload.Done {
		sse.Manager.Broadcast(payload.MessageID, sse.StreamMessage{
			Type:    "done",
			Content: payload.MessageID,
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

	g.JSON(201, response)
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

func (h *ServiceHandler) GetProcessedDocument(g *gin.Context) {
	service := g.GetString("service")
	if service != "ai-layer" {
		g.JSON(401, gin.H{"error": "unauthorized"})
		return
	}

	documentID := g.Query("document_id")
	sessionID := g.Query("session_id")
	if documentID == "" || sessionID == "" {
		g.JSON(400, gin.H{"error": "document id and session id are required"})
		return
	}

	document, err := h.processedDocumentsService.GetProcessedDocument(g.Request.Context(), documentID, sessionID)
	if err != nil {
		g.JSON(500, gin.H{"error": "failed to retrieve processed document"})
		return
	}

	if document == nil {
		g.JSON(404, gin.H{"error": "processed document not found"})
		return
	}

	g.JSON(200, document)
}

func (h *ServiceHandler) CreateProcessedDocument(g *gin.Context) {
	service := g.GetString("service")
	if service != "ai-layer" {
		g.JSON(401, gin.H{"error": "unauthorized"})
		return
	}

	var payload requests.CreateProcessedDocumentRequest
	if err := g.ShouldBindJSON(&payload); err != nil {
		g.JSON(400, gin.H{"error": "invalid request payload"})
		return
	}

	err := h.processedDocumentsService.CreateProcessedDocument(g.Request.Context(), &payload)
	if err != nil {
		g.JSON(500, gin.H{"error": "failed to create processed document"})
		return
	}

	g.JSON(201, "status: created")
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
