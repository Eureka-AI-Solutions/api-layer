package handlers

import (
	"encoding/json"
	"errors"

	"github.com/dimmig/api/internal/sse"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/models/responses"
	"github.com/dimmig/api/services"
	"github.com/dimmig/api/services/service_interfaces"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type DocumentsHandler struct {
	documentsService service_interfaces.DocumentServiceInterface
}

func NewDocumentsHandler(documentsService service_interfaces.DocumentServiceInterface) *DocumentsHandler {
	return &DocumentsHandler{documentsService: documentsService}
}

func documentsUserID(g *gin.Context) (uuid.UUID, bool) {
	ctxUserID := g.GetString("user_id")
	if ctxUserID == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return uuid.Nil, false
	}

	userID, err := uuid.Parse(ctxUserID)
	if err != nil {
		g.JSON(400, gin.H{"error": "invalid user id"})
		return uuid.Nil, false
	}
	return userID, true
}

func writeDocumentError(g *gin.Context, err error, message string) {
	if errors.Is(err, services.ErrDocumentNotFound) {
		g.JSON(404, gin.H{"error": "Document not found"})
		return
	}
	g.JSON(500, gin.H{"error": message})
}

func (d *DocumentsHandler) Upload(g *gin.Context) {
	ctxUserID := g.GetString("user_id")
	if ctxUserID == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}

	userID, err := uuid.Parse(ctxUserID)
	if err != nil {
		g.JSON(400, gin.H{"error": "invalid user id"})
		return
	}

	formData, err := g.FormFile("file")
	if err != nil {
		g.JSON(400, gin.H{"error": "File is required"})
		return
	}

	err = d.documentsService.UploadDocument(g.Request.Context(), formData, userID)
	if err != nil {
		g.JSON(500, gin.H{"error": "Failed to upload document"})
		return
	}

	g.JSON(200, gin.H{"message": "Document uploaded successfully"})
}

func (d *DocumentsHandler) Delete(g *gin.Context) {
	documentID := g.Param("document_id")
	if documentID == "" {
		g.JSON(400, gin.H{"error": "Document ID is required"})
		return
	}

	userID, ok := documentsUserID(g)
	if !ok {
		return
	}

	err := d.documentsService.DeleteDocument(g.Request.Context(), documentID, userID)
	if err != nil {
		writeDocumentError(g, err, "Failed to delete document")
		return
	}

	g.JSON(200, gin.H{"message": "Document deleted successfully"})
}

func (d *DocumentsHandler) GetByUser(g *gin.Context) {
	userIDCtx := g.GetString("user_id")
	if userIDCtx == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}

	userID, err := uuid.Parse(userIDCtx)
	if err != nil {
		g.JSON(400, gin.H{"error": "invalid user id"})
		return
	}

	documents, err := d.documentsService.GetDocumentsByUserID(g.Request.Context(), userID)
	if err != nil {
		g.JSON(500, gin.H{"error": "Failed to retrieve documents"})
		return
	}

	g.JSON(200, documents)
}

func (d *DocumentsHandler) Get(g *gin.Context) {
	documentID := g.Param("document_id")
	if documentID == "" {
		g.JSON(400, gin.H{"error": "Document ID is required"})
		return
	}

	userID, ok := documentsUserID(g)
	if !ok {
		return
	}

	url, err := d.documentsService.GetDocumentSignedURL(g.Request.Context(), documentID, userID)
	if err != nil {
		writeDocumentError(g, err, "Failed to retrieve document")
		return
	}
	if url == nil {
		g.JSON(500, gin.H{"error": "Failed to retrieve document"})
		return
	}

	g.JSON(200, responses.SignedURLResponse{URL: *url})
}

func (d *DocumentsHandler) GetDetails(g *gin.Context) {
	documentID := g.Param("document_id")
	if documentID == "" {
		g.JSON(400, gin.H{"error": "Document ID is required"})
		return
	}

	userID, ok := documentsUserID(g)
	if !ok {
		return
	}

	document, err := d.documentsService.GetOwnedDocumentDetails(g.Request.Context(), documentID, userID)
	if err != nil {
		writeDocumentError(g, err, "Failed to retrieve document metadata")
		return
	}
	if document == nil {
		g.JSON(500, gin.H{"error": "Failed to retrieve document metadata"})
		return
	}

	g.JSON(200, document)
}

// GetContent returns the extracted text of a document. The dashboard renders
// this and highlights the character range a citation points at.
func (d *DocumentsHandler) GetContent(g *gin.Context) {
	documentID := g.Param("document_id")
	if documentID == "" {
		g.JSON(400, gin.H{"error": "Document ID is required"})
		return
	}

	userIDCtx := g.GetString("user_id")
	if userIDCtx == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}

	userID, err := uuid.Parse(userIDCtx)
	if err != nil {
		g.JSON(400, gin.H{"error": "invalid user id"})
		return
	}

	content, err := d.documentsService.GetDocumentContent(g.Request.Context(), documentID, userID)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrDocumentNotFound):
			g.JSON(404, gin.H{"error": "Document not found"})
		case errors.Is(err, services.ErrDocumentContentMissing):
			g.JSON(404, gin.H{"error": "No extracted text available for this document"})
		default:
			g.JSON(500, gin.H{"error": "Failed to retrieve document content"})
		}
		return
	}

	g.JSON(200, content)
}

func (d *DocumentsHandler) Update(g *gin.Context) {
	documentID := g.Param("document_id")
	if documentID == "" {
		g.JSON(400, gin.H{"error": "Document ID is required"})
		return
	}

	userID, ok := documentsUserID(g)
	if !ok {
		return
	}

	var payload requests.UpdateDocumentRequest
	err := g.BindJSON(&payload)
	if err != nil {
		g.JSON(400, gin.H{"error": "Invalid request payload"})
		return
	}

	err = d.documentsService.UpdateDocument(g.Request.Context(), documentID, userID, &payload)
	if err != nil {
		writeDocumentError(g, err, "Failed to update document")
		return
	}

	g.JSON(200, gin.H{"message": "Document updated successfully"})
}

func (d *DocumentsHandler) RetryProcessing(g *gin.Context) {
	documentID := g.Param("document_id")
	if documentID == "" {
		g.JSON(400, gin.H{"error": "Document ID is required"})
		return
	}

	userID, ok := documentsUserID(g)
	if !ok {
		return
	}

	err := d.documentsService.TriggerDocumentProcessing(g.Request.Context(), documentID, userID)
	if err != nil {
		writeDocumentError(g, err, "Failed to update document")
		return
	}

	g.JSON(200, gin.H{"message": "Document updated successfully"})
}

func (d *DocumentsHandler) StreamStatus(g *gin.Context) {
	userIDCtx := g.GetString("user_id")
	if userIDCtx == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}

	userID, err := uuid.Parse(userIDCtx)
	if err != nil {
		g.JSON(400, gin.H{"error": "invalid user id"})
		return
	}

	g.Header("Content-Type", "text/event-stream")
	g.Header("Cache-Control", "no-cache")
	g.Header("Connection", "keep-alive")
	g.Header("X-Accel-Buffering", "no")

	// Use user ID as the channel key so all user's documents broadcast to same channel
	channelKey := "user-docs:" + userID.String()
	statusChan := make(chan sse.StreamMessage, 20)

	sse.Manager.AddConnection(channelKey, statusChan)

	defer func() {
		sse.Manager.RemoveConnection(channelKey, statusChan)
		// See chat_session_handler: the receiver must not close a channel the
		// manager may still be sending on.
	}()

	g.SSEvent("connected", userID.String())
	g.Writer.Flush()

	for {
		select {
		case msg := <-statusChan:
			switch msg.Type {
			case "status":
				statusJSON, _ := json.Marshal(msg)
				g.SSEvent("status", string(statusJSON))
				g.Writer.Flush()
			}
		case <-g.Request.Context().Done():
			return
		}
	}
}
