package handlers

import (
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/models/responses"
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

	err := d.documentsService.DeleteDocument(g.Request.Context(), documentID)
	if err != nil {
		g.JSON(500, gin.H{"error": "Failed to delete document"})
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

	url, err := d.documentsService.GetDocumentSignedURL(g.Request.Context(), documentID)
	if err != nil || url == nil {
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

	document, err := d.documentsService.GetDocumentDetails(g.Request.Context(), documentID)
	if err != nil || document == nil {
		g.JSON(500, gin.H{"error": "Failed to retrieve document metadata"})
		return
	}

	g.JSON(200, document)
}

func (d *DocumentsHandler) Update(g *gin.Context) {
	documentID := g.Param("document_id")
	if documentID == "" {
		g.JSON(400, gin.H{"error": "Document ID is required"})
		return
	}

	var payload requests.UpdateDocumentRequest
	err := g.BindJSON(&payload)
	if err != nil {
		g.JSON(400, gin.H{"error": "Invalid request payload"})
		return
	}

	err = d.documentsService.UpdateDocument(g.Request.Context(), documentID, &payload)
	if err != nil {
		g.JSON(500, gin.H{"error": "Failed to update document"})
		return
	}

	g.JSON(200, gin.H{"message": "Document updated successfully"})
}
