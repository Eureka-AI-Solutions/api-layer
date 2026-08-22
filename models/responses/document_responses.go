package responses

type SignedURLResponse struct {
	URL string `json:"url"`
}

// DocumentContentResponse carries the extracted text a citation's character
// offsets refer to, so the dashboard can render and highlight the passage.
type DocumentContentResponse struct {
	DocumentID string `json:"documentId"`
	Name       string `json:"name"`
	Ext        string `json:"ext"`
	Content    string `json:"content"`
}
