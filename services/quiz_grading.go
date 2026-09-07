package services

import (
	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/responses"
)

// GradeQuiz scores answers against questions. questions must be position-ordered;
// answers[i] is the option selected for questions[i], or -1 for unanswered.
// answers shorter than questions treats the missing tail as unanswered.
func GradeQuiz(questions []*models.QuizQuestion, answers []int) (int, []responses.QuizQuestionResult) {
	results := make([]responses.QuizQuestionResult, len(questions))
	score := 0

	for i, q := range questions {
		selected := -1
		if i < len(answers) {
			selected = answers[i]
		}

		correct := selected == q.CorrectIndex
		if correct {
			score++
		}

		results[i] = responses.QuizQuestionResult{
			Position:     q.Position,
			Selected:     selected,
			Correct:      correct,
			CorrectIndex: q.CorrectIndex,
			Explanation:  q.Explanation,
			Source: responses.QuizSubmitSource{
				DocumentID: uuidOrEmpty(q.SourceDocumentID),
				StartChar:  q.SourceStartChar,
				EndChar:    q.SourceEndChar,
			},
		}
	}

	return score, results
}
