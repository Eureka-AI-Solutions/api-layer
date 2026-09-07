package services

import (
	"testing"

	"github.com/dimmig/api/models"
	"github.com/google/uuid"
)

func gradingQuestions() []*models.QuizQuestion {
	return []*models.QuizQuestion{
		{ID: uuid.New(), Position: 0, CorrectIndex: 1, Explanation: "e0", SourceDocumentID: uuid.New(), SourceStartChar: 10, SourceEndChar: 20},
		{ID: uuid.New(), Position: 1, CorrectIndex: 3, Explanation: "e1", SourceStartChar: -1, SourceEndChar: -1},
		{ID: uuid.New(), Position: 2, CorrectIndex: 0, Explanation: "e2", SourceStartChar: -1, SourceEndChar: -1},
	}
}

func TestGradeQuiz(t *testing.T) {
	cases := []struct {
		name      string
		answers   []int
		wantScore int
		wantOK    []bool
	}{
		{"all correct", []int{1, 3, 0}, 3, []bool{true, true, true}},
		{"all wrong", []int{0, 0, 1}, 0, []bool{false, false, false}},
		{"partial", []int{1, 0, 0}, 2, []bool{true, false, true}},
		{"unanswered sentinel", []int{1, -1, -1}, 1, []bool{true, false, false}},
		{"short answers treated as unanswered", []int{1}, 1, []bool{true, false, false}},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			questions := gradingQuestions()
			score, results := GradeQuiz(questions, tt.answers)

			if score != tt.wantScore {
				t.Errorf("score: want %d, got %d", tt.wantScore, score)
			}
			if len(results) != len(questions) {
				t.Fatalf("want %d results, got %d", len(questions), len(results))
			}
			for i, r := range results {
				if r.Correct != tt.wantOK[i] {
					t.Errorf("q%d: want correct=%v, got %v", i, tt.wantOK[i], r.Correct)
				}
				if r.CorrectIndex != questions[i].CorrectIndex {
					t.Errorf("q%d: correctIndex leaked wrong value %d", i, r.CorrectIndex)
				}
				want := -1
				if i < len(tt.answers) {
					want = tt.answers[i]
				}
				if r.Selected != want {
					t.Errorf("q%d: selected want %d, got %d", i, want, r.Selected)
				}
			}
		})
	}
}

func TestGradeQuizSourceMapping(t *testing.T) {
	questions := gradingQuestions()
	_, results := GradeQuiz(questions, []int{1, 3, 0})

	if results[0].Source.DocumentID != questions[0].SourceDocumentID.String() {
		t.Errorf("want document id propagated, got %q", results[0].Source.DocumentID)
	}
	if results[1].Source.DocumentID != "" {
		t.Errorf("nil source document must render as empty string, got %q", results[1].Source.DocumentID)
	}
	if results[0].Source.StartChar != 10 || results[0].Source.EndChar != 20 {
		t.Errorf("char span not propagated: %+v", results[0].Source)
	}
}
