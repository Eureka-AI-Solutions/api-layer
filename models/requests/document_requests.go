package requests

type UpdateDocumentRequest struct {
	Name string `json:"name" binding:"required"`
}
