package services

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dimmig/api/assets"
	"github.com/dimmig/api/models"
	"github.com/go-pdf/fpdf"
	"github.com/google/uuid"
)

const (
	QuizExportVariantStudent = "student"
	QuizExportVariantKey     = "key"
	QuizExportVariantBoth    = "both"
)

var ErrQuizExportBadVariant = errors.New("invalid export variant")

const (
	pdfFont       = "NotoSans"
	pdfMargin     = 20.0
	pdfBodyPt     = 11.0
	pdfMetaPt     = 9.0
	pdfBodyLineMM = 6.0
)

// RenderQuizPDF builds a printable worksheet for a ready quiz. variant is one of
// student (questions only), key (questions + answers), or both (student sheet, a
// page break, then the key). Output is deterministic for a given quiz+variant
// except for the export date in the header.
func RenderQuizPDF(q *models.Quiz, docNames map[uuid.UUID]string, variant string) ([]byte, error) {
	return renderQuizPDF(q, docNames, variant, true)
}

func renderQuizPDF(q *models.Quiz, docNames map[uuid.UUID]string, variant string, compress bool) ([]byte, error) {
	if err := ValidateQuizExportVariant(variant); err != nil {
		return nil, err
	}

	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetCompression(compress)
	pdf.SetMargins(pdfMargin, pdfMargin, pdfMargin)
	pdf.SetAutoPageBreak(true, pdfMargin)
	pdf.AddUTF8FontFromBytes(pdfFont, "", assets.NotoSansRegular)
	pdf.AddUTF8FontFromBytes(pdfFont, "B", assets.NotoSansBold)
	pdf.AliasNbPages("{nb}")
	pdf.SetFooterFunc(func() {
		pdf.SetY(-15)
		pdf.SetFont(pdfFont, "", pdfMetaPt)
		pdf.SetTextColor(130, 130, 130)
		pdf.CellFormat(0, 10, fmt.Sprintf("Page %d / {nb}", pdf.PageNo()), "", 0, "C", false, 0, "")
		pdf.SetTextColor(0, 0, 0)
	})

	exportDate := time.Now().UTC().Format("2 January 2006")

	writeVariant := func(withAnswers, newPage bool) {
		if newPage {
			pdf.AddPage()
		}
		writeQuizHeader(pdf, q, docNames, exportDate, !withAnswers)
		for i, question := range q.Questions {
			writeQuizQuestion(pdf, i+1, question, docNames, withAnswers)
		}
	}

	switch variant {
	case QuizExportVariantStudent:
		writeVariant(false, true)
	case QuizExportVariantKey:
		writeVariant(true, true)
	case QuizExportVariantBoth:
		writeVariant(false, true)
		pdf.AddPage()
		pdf.SetFont(pdfFont, "B", 14)
		pdf.CellFormat(0, 10, "Answer key", "", 1, "C", false, 0, "")
		pdf.Ln(4)
		writeVariant(true, false)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ValidateQuizExportVariant reports whether variant is a supported export mode.
func ValidateQuizExportVariant(variant string) error {
	switch variant {
	case QuizExportVariantStudent, QuizExportVariantKey, QuizExportVariantBoth:
		return nil
	default:
		return ErrQuizExportBadVariant
	}
}

func writeQuizHeader(pdf *fpdf.Fpdf, q *models.Quiz, docNames map[uuid.UUID]string, exportDate string, blanks bool) {
	pdf.SetFont(pdfFont, "B", 16)
	pdf.MultiCell(0, 8, q.Title, "", "L", false)
	pdf.Ln(1)

	pdf.SetFont(pdfFont, "", pdfMetaPt)
	pdf.SetTextColor(90, 90, 90)
	meta := fmt.Sprintf("Sources: %s   |   Difficulty: %s   |   Questions: %d   |   Exported: %s",
		quizSourceList(q, docNames), capitalize(q.Difficulty), len(q.Questions), exportDate)
	pdf.MultiCell(0, 5, meta, "", "L", false)
	pdf.SetTextColor(0, 0, 0)
	pdf.Ln(3)

	if blanks {
		pdf.SetFont(pdfFont, "", pdfBodyPt)
		pdf.CellFormat(0, 8, "Name: __________________________     Date: ______________     Class: ______________", "", 1, "L", false, 0, "")
		pdf.Ln(3)
	}
}

func writeQuizQuestion(pdf *fpdf.Fpdf, n int, q *models.QuizQuestion, docNames map[uuid.UUID]string, withAnswers bool) {
	pdf.SetFont(pdfFont, "B", pdfBodyPt)
	pdf.MultiCell(0, pdfBodyLineMM, fmt.Sprintf("%d. %s", n, q.Stem), "", "L", false)

	pdf.SetFont(pdfFont, "", pdfBodyPt)
	for i, opt := range q.Options {
		correct := withAnswers && i == q.CorrectIndex
		if correct {
			pdf.SetFont(pdfFont, "B", pdfBodyPt)
		}
		line := fmt.Sprintf("%s) %s", optionLetter(i), opt)
		if correct {
			line += "  (correct)"
		}
		pdf.MultiCell(0, pdfBodyLineMM, line, "", "L", false)
		if correct {
			pdf.SetFont(pdfFont, "", pdfBodyPt)
		}
	}

	pdf.Ln(1)
	if withAnswers {
		pdf.MultiCell(0, pdfBodyLineMM, "Answer: "+optionLetter(q.CorrectIndex), "", "L", false)
		if q.Explanation != "" {
			pdf.MultiCell(0, pdfBodyLineMM, "Explanation: "+q.Explanation, "", "L", false)
		}
		if src := quizSourceLine(q, docNames); src != "" {
			pdf.MultiCell(0, pdfBodyLineMM, src, "", "L", false)
		}
	} else {
		pdf.MultiCell(0, pdfBodyLineMM, "Answer: ____________________", "", "L", false)
	}
	pdf.Ln(4)
}

func quizSourceList(q *models.Quiz, docNames map[uuid.UUID]string) string {
	names := make([]string, 0, len(q.DocumentIDs))
	for _, id := range q.DocumentIDs {
		if name, ok := docNames[id]; ok && name != "" {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return "-"
	}
	return strings.Join(names, ", ")
}

func quizSourceLine(q *models.QuizQuestion, docNames map[uuid.UUID]string) string {
	if q.SourceDocumentID == uuid.Nil {
		return ""
	}
	name, ok := docNames[q.SourceDocumentID]
	if !ok || name == "" {
		return ""
	}
	if q.SourceStartChar != q.SourceEndChar {
		return fmt.Sprintf("Source: %s (chars %d-%d)", name, q.SourceStartChar, q.SourceEndChar)
	}
	return "Source: " + name
}

func optionLetter(i int) string {
	if i >= 0 && i < 26 {
		return string(rune('A' + i))
	}
	return fmt.Sprintf("%d", i+1)
}

func capitalize(s string) string {
	if s == "" {
		return "-"
	}
	r := []rune(s)
	return strings.ToUpper(string(r[0])) + string(r[1:])
}
