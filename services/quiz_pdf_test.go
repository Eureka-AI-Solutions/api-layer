package services

import (
	"bytes"
	"testing"
	"unicode/utf16"

	"github.com/dimmig/api/models"
	"github.com/google/uuid"
)

func utf16beNoBOM(s string) []byte {
	units := utf16.Encode([]rune(s))
	b := make([]byte, 0, len(units)*2)
	for _, u := range units {
		b = append(b, byte(u>>8), byte(u))
	}
	return b
}

// pdfHasText looks for s in an uncompressed fpdf stream (utf-16be, escaped), within one line
func pdfHasText(pdf []byte, s string) bool {
	raw := utf16beNoBOM(s)
	esc := make([]byte, 0, len(raw))
	for _, c := range raw {
		if c == '(' || c == ')' || c == '\\' || c == '\r' {
			esc = append(esc, '\\')
		}
		esc = append(esc, c)
	}
	return bytes.Contains(pdf, esc)
}

func pageCount(pdf []byte) int {
	return bytes.Count(pdf, []byte("/Contents "))
}

const cyrillicStem = "Яка причина Привіт"

func exportFixtureQuiz() (*models.Quiz, map[uuid.UUID]string) {
	docID := uuid.New()
	quiz := &models.Quiz{
		ID:          uuid.New(),
		Title:       "Chapter 4 Review",
		DocumentIDs: []uuid.UUID{docID},
		Difficulty:  "medium",
		Status:      models.QuizStatusReady,
		Questions: []*models.QuizQuestion{
			{
				Position: 0, Stem: cyrillicStem,
				Options:          []string{"Перша", "Друга", "Третя", "Четверта"},
				CorrectIndex:     2,
				Explanation:      "Because option three follows from the broker topology.",
				SourceDocumentID: docID, SourceStartChar: 10, SourceEndChar: 42,
			},
			{
				Position: 1, Stem: "What binds a queue to an exchange?",
				Options:      []string{"A routing key", "A socket", "A cursor", "A mutex"},
				CorrectIndex: 0,
				Explanation:  "The binding carries the routing key.",
				// SourceDocumentID nil -> no Source line.
			},
			{
				Position: 2, Stem: "Which layer owns quiz grading?",
				Options:          []string{"Frontend", "Go API", "AI layer", "Broker"},
				CorrectIndex:     1,
				Explanation:      "GradeQuiz runs in the Go tier.",
				SourceDocumentID: docID, SourceStartChar: 5, SourceEndChar: 5,
			},
		},
	}
	return quiz, map[uuid.UUID]string{docID: "Networking Notes.pdf"}
}

func TestRenderQuizPDFVariants(t *testing.T) {
	quiz, names := exportFixtureQuiz()

	for _, variant := range []string{QuizExportVariantStudent, QuizExportVariantKey, QuizExportVariantBoth} {
		data, err := RenderQuizPDF(quiz, names, variant)
		if err != nil {
			t.Fatalf("%s: %v", variant, err)
		}
		if !bytes.HasPrefix(data, []byte("%PDF")) {
			t.Errorf("%s: missing %%PDF header", variant)
		}
		if len(data) < 2000 {
			t.Errorf("%s: suspiciously small (%d bytes)", variant, len(data))
		}
	}

	if _, err := RenderQuizPDF(quiz, names, "bogus"); err != ErrQuizExportBadVariant {
		t.Errorf("bad variant: want ErrQuizExportBadVariant, got %v", err)
	}
}

func TestRenderQuizPDFStudentHidesAnswers(t *testing.T) {
	quiz, names := exportFixtureQuiz()
	data, err := renderQuizPDF(quiz, names, QuizExportVariantStudent, false)
	if err != nil {
		t.Fatalf("render: %v", err)
	}

	if pdfHasText(data, "Explanation:") {
		t.Error("student sheet leaks the Explanation label")
	}
	for _, q := range quiz.Questions {
		if pdfHasText(data, "Answer: "+optionLetter(q.CorrectIndex)) {
			t.Errorf("student sheet leaks the correct answer %q", optionLetter(q.CorrectIndex))
		}
		if pdfHasText(data, q.Explanation) {
			t.Error("student sheet leaks explanation prose")
		}
	}
	if !pdfHasText(data, "Answer: ____") {
		t.Error("student sheet should have a write-in answer blank")
	}
}

func TestRenderQuizPDFKeyShowsAnswers(t *testing.T) {
	quiz, names := exportFixtureQuiz()
	data, err := renderQuizPDF(quiz, names, QuizExportVariantKey, false)
	if err != nil {
		t.Fatalf("render: %v", err)
	}

	if !pdfHasText(data, "Explanation:") {
		t.Error("key should contain the Explanation label")
	}
	if !pdfHasText(data, "Answer: C") {
		t.Error("key should mark the correct answer letter for Q1 (index 2)")
	}
	if !pdfHasText(data, "Source: Networking Notes.pdf") {
		t.Error("key should render the source line")
	}
	if !pdfHasText(data, "chars 10–42") {
		t.Error("key should render the source char range")
	}
	if pdfHasText(data, "chars 5") {
		t.Error("equal start/end char range must be omitted")
	}
}

func TestRenderQuizPDFCyrillicRoundTrips(t *testing.T) {
	quiz, names := exportFixtureQuiz()
	data, err := renderQuizPDF(quiz, names, QuizExportVariantKey, false)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !pdfHasText(data, cyrillicStem) {
		t.Error("Cyrillic stem did not round-trip into the content stream (mojibake or wrong font path)")
	}
	if !pdfHasText(data, "Перша") {
		t.Error("Cyrillic option text did not round-trip")
	}
}

func TestRenderQuizPDFWorksFromAnotherCWD(t *testing.T) {
	// fonts have to be embedded, a file path would break outside the module root
	t.Chdir(t.TempDir())

	quiz, names := exportFixtureQuiz()
	data, err := RenderQuizPDF(quiz, names, QuizExportVariantKey)
	if err != nil {
		t.Fatalf("render from alternate CWD: %v", err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF")) {
		t.Error("render from alternate CWD produced a non-PDF")
	}
}

func TestRenderQuizPDFBothHasMorePages(t *testing.T) {
	quiz, names := exportFixtureQuiz()

	student, err := renderQuizPDF(quiz, names, QuizExportVariantStudent, false)
	if err != nil {
		t.Fatalf("student: %v", err)
	}
	both, err := renderQuizPDF(quiz, names, QuizExportVariantBoth, false)
	if err != nil {
		t.Fatalf("both: %v", err)
	}

	if pageCount(both) <= pageCount(student) {
		t.Errorf("both (%d pages) should exceed student alone (%d pages)", pageCount(both), pageCount(student))
	}
}
