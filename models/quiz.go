package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type QuizStatus string

const (
	QuizStatusGenerating QuizStatus = "generating"
	QuizStatusReady      QuizStatus = "ready"
	QuizStatusFailed     QuizStatus = "failed"
)

type QuizDifficulty string

const (
	QuizDifficultyEasy   QuizDifficulty = "easy"
	QuizDifficultyMedium QuizDifficulty = "medium"
	QuizDifficultyHard   QuizDifficulty = "hard"
)

type Quiz struct {
	bun.BaseModel `bun:"table:quizzes,alias:quiz"`
	Base
	ID           uuid.UUID   `json:"id" bun:"id,pk"`
	UserID       uuid.UUID   `json:"userId" bun:"user_id,notnull"`
	Title        string      `json:"title" bun:"title,notnull,default:''"`
	DocumentIDs  []uuid.UUID `json:"documentIds" bun:"document_ids,array,nullzero"`
	NumQuestions int         `json:"numQuestions" bun:"num_questions,notnull"`
	Difficulty   string      `json:"difficulty" bun:"difficulty,notnull,default:'medium'"`
	Topic        string      `json:"topic" bun:"topic,nullzero"`
	Status       QuizStatus  `json:"status" bun:"status,notnull"`
	Error        string      `json:"error" bun:"error,nullzero"`

	Questions []*QuizQuestion `json:"questions,omitempty" bun:"rel:has-many,join:id=quiz_id"`
}

type QuizQuestion struct {
	bun.BaseModel `bun:"table:quiz_questions,alias:quiz_question"`
	Base
	ID               uuid.UUID `json:"id" bun:"id,pk"`
	QuizID           uuid.UUID `json:"quizId" bun:"quiz_id,notnull"`
	Position         int       `json:"position" bun:"position,notnull"`
	Stem             string    `json:"stem" bun:"stem,notnull"`
	Options          []string  `json:"options" bun:"options,array,notnull"`
	CorrectIndex     int       `json:"correctIndex" bun:"correct_index,notnull"`
	Explanation      string    `json:"explanation" bun:"explanation,notnull,default:''"`
	SourceDocumentID uuid.UUID `json:"sourceDocumentId" bun:"source_document_id,nullzero"`
	SourceChunkID    string    `json:"sourceChunkId" bun:"source_chunk_id,nullzero"`
	// No `default:` tag here: bun substitutes DEFAULT for a zero value, which
	// rewrote a legitimate offset of 0 (the document's first chunk) to -1 and
	// silently broke "view source" for questions drawn from it.
	SourceStartChar int `json:"sourceStartChar" bun:"source_start_char,notnull"`
	SourceEndChar   int `json:"sourceEndChar" bun:"source_end_char,notnull"`
}

type QuizAttempt struct {
	bun.BaseModel `bun:"table:quiz_attempts,alias:quiz_attempt"`
	Base
	ID          uuid.UUID `json:"id" bun:"id,pk"`
	QuizID      uuid.UUID `json:"quizId" bun:"quiz_id,notnull"`
	UserID      uuid.UUID `json:"userId" bun:"user_id,notnull"`
	Answers     []int     `json:"answers" bun:"answers,array,notnull"`
	Score       int       `json:"score" bun:"score,notnull"`
	Total       int       `json:"total" bun:"total,notnull"`
	SubmittedAt time.Time `json:"submittedAt" bun:"submitted_at,notnull,default:current_timestamp"`
}
