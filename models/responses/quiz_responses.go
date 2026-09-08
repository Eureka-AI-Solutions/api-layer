package responses

import "time"

type QuizListItem struct {
	ID           string    `json:"id"`
	Title        string    `json:"title"`
	Status       string    `json:"status"`
	NumQuestions int       `json:"numQuestions"`
	Difficulty   string    `json:"difficulty"`
	CreatedAt    time.Time `json:"createdAt"`
}

type QuizSource struct {
	DocumentID string `json:"documentId"`
	ChunkID    string `json:"chunkId"`
	StartChar  int    `json:"startChar"`
	EndChar    int    `json:"endChar"`
}

type QuizQuestionView struct {
	Position     int         `json:"position"`
	Stem         string      `json:"stem"`
	Options      []string    `json:"options"`
	CorrectIndex *int        `json:"correctIndex,omitempty"`
	Explanation  string      `json:"explanation,omitempty"`
	Source       *QuizSource `json:"source,omitempty"`
}

type QuizDetail struct {
	ID           string             `json:"id"`
	Title        string             `json:"title"`
	Status       string             `json:"status"`
	Difficulty   string             `json:"difficulty"`
	Topic        string             `json:"topic"`
	NumQuestions int                `json:"numQuestions"`
	Questions    []QuizQuestionView `json:"questions"`
}

type QuizCreateResponse struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

type QuizSubmitSource struct {
	DocumentID   string `json:"documentId"`
	StartChar    int    `json:"startChar"`
	EndChar      int    `json:"endChar"`
	ChunkContent string `json:"chunkContent"`
}

type QuizQuestionResult struct {
	Position     int              `json:"position"`
	Selected     int              `json:"selected"`
	Correct      bool             `json:"correct"`
	CorrectIndex int              `json:"correctIndex"`
	Explanation  string           `json:"explanation"`
	Source       QuizSubmitSource `json:"source"`
}

type QuizSubmitResult struct {
	Score   int                  `json:"score"`
	Total   int                  `json:"total"`
	Results []QuizQuestionResult `json:"results"`
}

type QuizExportEmailResponse struct {
	Sent int `json:"sent"`
}

type QuizAttemptSummary struct {
	ID          string    `json:"id"`
	Score       int       `json:"score"`
	Total       int       `json:"total"`
	SubmittedAt time.Time `json:"submittedAt"`
}
