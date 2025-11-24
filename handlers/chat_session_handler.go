package handlers

import (
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/services/service_interfaces"
	"github.com/gin-gonic/gin"
)

type ChatSessionHandler struct {
	chatSessionService service_interfaces.ChatSessionServiceInterface
	chatMessageService service_interfaces.ChatMessageServiceInterface
}

func NewChatSessionHandler(chatSessionService service_interfaces.ChatSessionServiceInterface, chatMessageService service_interfaces.ChatMessageServiceInterface) *ChatSessionHandler {
	return &ChatSessionHandler{chatSessionService: chatSessionService, chatMessageService: chatMessageService}
}

func (h *ChatSessionHandler) Create(g *gin.Context) {
	userIDCtx := g.GetString("user_id")
	if userIDCtx == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}

	var payload requests.CreateChatSessionRequest
	if err := g.ShouldBindJSON(&payload); err != nil {
		g.JSON(400, gin.H{"error": "invalid request payload"})
		return
	}

	if payload.UserID != userIDCtx {
		g.JSON(403, gin.H{"error": "user id mismatch"})
		return
	}

	err := h.chatSessionService.CreateChatSession(g.Request.Context(), &payload)
	if err != nil {
		g.JSON(500, gin.H{"error": "failed to create chat session"})
		return
	}

	g.JSON(201, gin.H{"message": "chat session created successfully"})
}

func (h *ChatSessionHandler) Get(g *gin.Context) {
	chatSessionID := g.Param("chat_session_id")
	if chatSessionID == "" {
		g.JSON(400, gin.H{"error": "chat session id is required"})
		return
	}

	chatSession, err := h.chatSessionService.GetChatSession(g.Request.Context(), chatSessionID)
	if err != nil {
		g.JSON(500, gin.H{"error": "failed to get chat session"})
		return
	}

	g.JSON(200, chatSession)
}

func (h *ChatSessionHandler) Delete(g *gin.Context) {
	chatSessionID := g.Param("chat_session_id")
	if chatSessionID == "" {
		g.JSON(400, gin.H{"error": "chat session id is required"})
		return
	}

	err := h.chatSessionService.DeleteChatSessionAndMessages(g.Request.Context(), chatSessionID)
	if err != nil {
		g.JSON(500, gin.H{"error": "failed to delete chat session"})
		return
	}

	g.JSON(200, gin.H{"message": "chat session deleted successfully"})
}

func (h *ChatSessionHandler) ListByUser(g *gin.Context) {
	userIDCtx := g.GetString("user_id")
	if userIDCtx == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}

	chatSessions, err := h.chatSessionService.ListChatSessionsByUserID(g.Request.Context(), userIDCtx)
	if err != nil {
		g.JSON(500, gin.H{"error": "failed to list chat sessions"})
		return
	}

	g.JSON(200, chatSessions)
}

func (h *ChatSessionHandler) AddMessage(g *gin.Context) {
	userIDCtx := g.GetString("user_id")
	if userIDCtx == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}

	var payload requests.AddChatMessageRequest
	if err := g.ShouldBindJSON(&payload); err != nil {
		g.JSON(400, gin.H{"error": "invalid request payload"})
		return
	}

	if payload.UserID != userIDCtx {
		g.JSON(403, gin.H{"error": "user id mismatch"})
		return
	}

	response, err := h.chatMessageService.CreateChatMessage(g.Request.Context(), &payload)
	if err != nil {
		g.JSON(500, gin.H{"error": "failed to add message to chat session"})
		return
	}

	g.JSON(201, response)
}

func (h *ChatSessionHandler) ListMessages(g *gin.Context) {
	chatSessionID := g.Param("chat_session_id")
	if chatSessionID == "" {
		g.JSON(400, gin.H{"error": "chat session id is required"})
		return
	}

	messages, err := h.chatMessageService.GetMessagesByChatSessionID(g.Request.Context(), chatSessionID)
	if err != nil {
		g.JSON(500, gin.H{"error": "failed to list messages"})
		return
	}

	g.JSON(200, messages)
}
