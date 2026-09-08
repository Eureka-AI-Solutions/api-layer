package requests

type CreateQuizRequest struct {
	DocumentIDs  []string `json:"documentIds" binding:"required,min=1,dive,uuid4"`
	NumQuestions int      `json:"numQuestions" binding:"required,min=3,max=20"`
	Difficulty   string   `json:"difficulty"`
	Topic        string   `json:"topic"`
}

type SubmitQuizRequest struct {
	Answers []int `json:"answers" binding:"required"`
}

type QuizQuestionInput struct {
	Stem             string   `json:"stem"`
	Options          []string `json:"options"`
	CorrectIndex     int      `json:"correctIndex"`
	Explanation      string   `json:"explanation"`
	SourceDocumentID string   `json:"sourceDocumentId"`
	SourceChunkID    string   `json:"sourceChunkId"`
	SourceStartChar  int      `json:"sourceStartChar"`
	SourceEndChar    int      `json:"sourceEndChar"`
}

type ExportQuizEmailRequest struct {
	Variant    string   `json:"variant"`
	Recipients []string `json:"recipients"`
	Message    string   `json:"message"`
}

type ReceiveQuizQuestionsRequest struct {
	Questions []QuizQuestionInput `json:"questions"`
	Error     string              `json:"error"`
}
