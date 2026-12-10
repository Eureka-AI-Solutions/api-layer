package handlers

import (
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/dimmig/api/internal/sse"
	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/services"
	"github.com/dimmig/api/services/service_interfaces"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ChatSessionHandler struct {
	chatSessionService service_interfaces.ChatSessionServiceInterface
	chatMessageService service_interfaces.ChatMessageServiceInterface
}

func NewChatSessionHandler(
	chatSessionService service_interfaces.ChatSessionServiceInterface,
	chatMessageService service_interfaces.ChatMessageServiceInterface,
) *ChatSessionHandler {
	return &ChatSessionHandler{
		chatSessionService: chatSessionService,
		chatMessageService: chatMessageService,
	}
}

func writeChatSessionError(g *gin.Context, err error, message string) {
	if errors.Is(err, services.ErrChatSessionNotFound) {
		g.JSON(404, gin.H{"error": "chat session not found"})
		return
	}
	g.JSON(500, gin.H{"error": message})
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
	userIDCtx := g.GetString("user_id")
	if userIDCtx == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}

	chatSessionID := g.Param("chat_session_id")
	if chatSessionID == "" {
		g.JSON(400, gin.H{"error": "chat session id is required"})
		return
	}

	chatSession, err := h.chatSessionService.GetOwnedChatSession(g.Request.Context(), chatSessionID, userIDCtx)
	if err != nil {
		writeChatSessionError(g, err, "failed to get chat session")
		return
	}

	g.JSON(200, chatSession)
}

func (h *ChatSessionHandler) Delete(g *gin.Context) {
	userIDCtx := g.GetString("user_id")
	if userIDCtx == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}

	chatSessionID := g.Param("chat_session_id")
	if chatSessionID == "" {
		g.JSON(400, gin.H{"error": "chat session id is required"})
		return
	}

	err := h.chatSessionService.DeleteChatSessionAndMessages(g.Request.Context(), chatSessionID, userIDCtx)
	if err != nil {
		writeChatSessionError(g, err, "failed to delete chat session")
		return
	}

	g.JSON(200, gin.H{"message": "chat session deleted successfully"})
}

func (h *ChatSessionHandler) UpdateMode(g *gin.Context) {
	userIDCtx := g.GetString("user_id")
	if userIDCtx == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}

	chatSessionID := g.Param("chat_session_id")
	if chatSessionID == "" {
		g.JSON(400, gin.H{"error": "chat session id is required"})
		return
	}

	var payload requests.UpdateChatSessionModeRequest
	if err := g.ShouldBindJSON(&payload); err != nil {
		g.JSON(400, gin.H{"error": "invalid request payload"})
		return
	}

	err := h.chatSessionService.SetSocraticMode(g.Request.Context(), chatSessionID, userIDCtx, payload.SocraticMode)
	if err != nil {
		writeChatSessionError(g, err, "failed to update chat mode")
		return
	}

	g.JSON(200, gin.H{"status": "ok"})
}

const maxChatSessionPageSize = 100

func parseChatSessionListOptions(g *gin.Context) (models.ChatSessionListOptions, error) {
	opts := models.ChatSessionListOptions{Query: g.Query("q")}

	if raw, ok := g.GetQuery("limit"); ok {
		limit, err := strconv.Atoi(raw)
		if err != nil {
			return opts, errors.New("invalid limit")
		}
		opts.Limit = min(max(limit, 1), maxChatSessionPageSize)
	}

	if raw := g.Query("before"); raw != "" {
		before, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			return opts, errors.New("invalid before")
		}
		opts.Before = &before
	}

	if raw := g.Query("beforeId"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return opts, errors.New("invalid beforeId")
		}
		opts.BeforeID = &id
	}

	return opts, nil
}

func (h *ChatSessionHandler) ListByUser(g *gin.Context) {
	userIDCtx := g.GetString("user_id")
	if userIDCtx == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}

	opts, err := parseChatSessionListOptions(g)
	if err != nil {
		g.JSON(400, gin.H{"error": err.Error()})
		return
	}

	chatSessions, err := h.chatSessionService.ListChatSessionsByUserID(g.Request.Context(), userIDCtx, opts)
	if err != nil {
		g.JSON(500, gin.H{"error": "failed to list chat sessions"})
		return
	}
	if opts.Limit > 0 && chatSessions == nil {
		chatSessions = []*models.ChatSession{}
	}

	g.JSON(200, chatSessions)
}

func (h *ChatSessionHandler) AddMessage(g *gin.Context) {
	userIDCtx := g.GetString("user_id")
	service := g.GetString("service")
	if userIDCtx == "" && service != "ai-layer" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}

	var payload requests.AddChatMessageRequest
	if err := g.ShouldBindJSON(&payload); err != nil {
		g.JSON(400, gin.H{"error": "invalid request payload"})
		return
	}

	if !models.IsValidRetrievalFocus(payload.RetrievalFocus) || !models.IsValidAnswerStyle(payload.AnswerStyle) {
		g.JSON(400, gin.H{"error": "invalid answer controls"})
		return
	}

	if err := payload.RetrievalSettings.Validate(); err != nil {
		g.JSON(400, gin.H{"error": "invalid answer controls"})
		return
	}

	if payload.UserID != userIDCtx && service != "ai-layer" {
		g.JSON(403, gin.H{"error": "user id mismatch"})
		return
	}

	payload.Sender = models.SenderUser

	response, err := h.chatMessageService.CreateUserChatMessage(g.Request.Context(), userIDCtx, &payload)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrChatSessionNotFound), errors.Is(err, services.ErrDocumentNotFound):
			g.JSON(404, gin.H{"error": "chat session or document not found"})
		case errors.Is(err, services.ErrChatMessageInvalid):
			g.JSON(400, gin.H{"error": "invalid request payload"})
		default:
			g.JSON(500, gin.H{"error": "failed to add message to chat session"})
		}
		return
	}

	g.JSON(201, response)
}

func (h *ChatSessionHandler) AnswerControls(g *gin.Context) {
	g.JSON(200, gin.H{
		"retrievalFocus": models.RetrievalFocusOptions,
		"answerStyle":    models.AnswerStyleOptions,
		"retrievalSettings": gin.H{
			"candidates":  gin.H{"min": models.MinCandidates, "max": models.MaxCandidates},
			"topN":        gin.H{"min": models.MinTopN, "max": models.MaxTopN},
			"temperature": gin.H{"min": models.MinTemp, "max": models.MaxTemp},
		},
		"generationModels": models.GenerationModelOptions(),
	})
}

func (h *ChatSessionHandler) ListMessages(g *gin.Context) {
	userIDCtx := g.GetString("user_id")
	if userIDCtx == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}

	chatSessionID := g.Param("chat_session_id")
	if chatSessionID == "" {
		g.JSON(400, gin.H{"error": "chat session id is required"})
		return
	}

	messages, err := h.chatMessageService.GetMessagesByChatSessionID(g.Request.Context(), chatSessionID, userIDCtx)
	if err != nil {
		writeChatSessionError(g, err, "failed to list messages")
		return
	}

	g.JSON(200, messages)
}

func (h *ChatSessionHandler) PendingMessage(g *gin.Context) {
	userIDCtx := g.GetString("user_id")
	if userIDCtx == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}
	sessionID := g.Param("chat_session_id")
	if _, err := h.chatSessionService.GetOwnedChatSession(g.Request.Context(), sessionID, userIDCtx); err != nil {
		writeChatSessionError(g, err, "failed to get chat session")
		return
	}
	messageID, _ := sse.Manager.PendingMessage(sessionID)
	g.JSON(200, gin.H{"messageId": messageID})
}

func (h *ChatSessionHandler) StreamChatResponse(g *gin.Context) {
	userIDCtx := g.GetString("user_id")
	messageID := g.Query("message_id")
	sessionID := g.Query("session_id")

	if userIDCtx == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}

	if messageID == "" || sessionID == "" {
		g.JSON(400, gin.H{"error": "missing message_id or session_id"})
		return
	}

	session, err := h.chatSessionService.GetOwnedChatSession(g.Request.Context(), sessionID, userIDCtx)
	if err != nil {
		writeChatSessionError(g, err, "failed to get chat session")
		return
	}

	if !sessionHasMessage(session, messageID) {
		g.JSON(404, gin.H{"error": "message not found"})
		return
	}

	g.Header("Content-Type", "text/event-stream")
	g.Header("Cache-Control", "no-cache")
	g.Header("Connection", "keep-alive")
	g.Header("X-Accel-Buffering", "no")

	chunkChan := make(chan sse.StreamMessage, 10)

	replay := sse.Manager.AddConnectionWithReplay(messageID, chunkChan)

	defer func() {
		sse.Manager.RemoveConnection(messageID, chunkChan)
		// Deliberately not closed: Broadcast is the sender, and a sender may still
		// hold a reference from before the removal. Closing here races into a
		// "send on closed channel" panic that drops a token mid-stream.
	}()

	g.SSEvent("connected", messageID)
	g.Writer.Flush()

	for _, msg := range replay {
		if writeStreamMessage(g, msg) {
			return
		}
	}
	// Lets the client tell replayed steps from live ones.
	g.SSEvent("replayed", "")
	g.Writer.Flush()

	// Timeout: if no message arrives for 3 minutes, close with error
	timeout := time.NewTimer(3 * time.Minute)
	defer timeout.Stop()

	for {
		select {
		case msg := <-chunkChan:
			// Reset timeout on every received message
			if !timeout.Stop() {
				select {
				case <-timeout.C:
				default:
				}
			}
			timeout.Reset(3 * time.Minute)

			if writeStreamMessage(g, msg) {
				return
			}
		case <-timeout.C:
			g.SSEvent("error", "Response timed out. Please try again.")
			g.Writer.Flush()
			return
		case <-g.Request.Context().Done():
			return
		}
	}
}

// writeStreamMessage emits one SSE event; it reports true when the stream is finished.
func writeStreamMessage(g *gin.Context, msg sse.StreamMessage) bool {
	switch msg.Type {
	case "chunk":
		chunkJSON, _ := json.Marshal(msg.Content)
		g.SSEvent("message", chunkJSON)
	case "step":
		g.SSEvent("step", msg.Content)
	case "done":
		chunkJSON, _ := json.Marshal(msg.Content)
		g.SSEvent("done", chunkJSON)
	case "error":
		g.SSEvent("error", msg.Content)
	default:
		return false
	}
	g.Writer.Flush()
	return msg.Type == "done" || msg.Type == "error"
}

func sessionHasMessage(session *models.ChatSession, messageID string) bool {
	id, err := uuid.Parse(messageID)
	if err != nil {
		return false
	}
	for _, m := range session.Messages {
		if m.ID == id {
			return true
		}
	}
	return false
}

func (h *ChatSessionHandler) StreamTitleUpdates(g *gin.Context) {
	userIDCtx := g.GetString("user_id")
	if userIDCtx == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}

	sessionID := g.Param("chat_session_id")
	if _, err := h.chatSessionService.GetOwnedChatSession(g.Request.Context(), sessionID, userIDCtx); err != nil {
		writeChatSessionError(g, err, "failed to get chat session")
		return
	}

	g.Header("Content-Type", "text/event-stream")
	g.Header("Cache-Control", "no-cache")
	g.Header("Connection", "keep-alive")
	g.Header("X-Accel-Buffering", "no")

	titleChan := make(chan sse.StreamMessage, 10)
	sse.Manager.AddConnection(sessionID, titleChan)

	defer func() {
		sse.Manager.RemoveConnection(sessionID, titleChan)
		// See the note above: the receiver must not close a channel the manager sends on.
	}()

	g.SSEvent("connected", sessionID)
	g.Writer.Flush()

	for {
		select {
		case msg := <-titleChan:
			if msg.Type == "title_update" {
				g.SSEvent("title_update", msg.Content)
				g.Writer.Flush()
			}
		case <-g.Request.Context().Done():
			return
		}
	}
}
