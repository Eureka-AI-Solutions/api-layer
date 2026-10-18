package services

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/gin-gonic/gin"
)

const messageID = "11111111-1111-1111-1111-111111111111"

func intPtr(v int) *int { return &v }

func citationRequest(payloads ...requests.CitationPayload) *requests.CreateCitationsRequest {
	return &requests.CreateCitationsRequest{MessageID: messageID, Citations: payloads}
}

func TestCreateCitationsMapsPayloadFields(t *testing.T) {
	repo := &fakeCitationRepo{}
	svc := NewSourceCitationService(repo)

	err := svc.CreateCitations(context.Background(), citationRequest(requests.CitationPayload{
		DocumentID:     "doc-1",
		DocumentName:   "Book.pdf",
		ChunkContent:   "the cited passage",
		RelevanceScore: 0.87,
		Position:       3,
		ChunkID:        "chunk-9",
		StartChar:      intPtr(1200),
		EndChar:        intPtr(1900),
		Page:           42,
		SectionPath:    "Ch 2 > A",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	saved := repo.last()
	if len(saved) != 1 {
		t.Fatalf("want 1 citation saved, got %d", len(saved))
	}
	c := saved[0]

	checks := []struct {
		field string
		got   any
		want  any
	}{
		{"DocumentID", c.DocumentID, "doc-1"},
		{"DocumentName", c.DocumentName, "Book.pdf"},
		{"ChunkContent", c.ChunkContent, "the cited passage"},
		{"Position", c.Position, 3},
		{"ChunkID", c.ChunkID, "chunk-9"},
		{"StartChar", c.StartChar, 1200},
		{"EndChar", c.EndChar, 1900},
		{"Page", c.Page, 42},
		{"SectionPath", c.SectionPath, "Ch 2 > A"},
		{"MessageID", c.MessageID.String(), messageID},
	}
	for _, ch := range checks {
		if ch.got != ch.want {
			t.Errorf("%s: want %v, got %v", ch.field, ch.want, ch.got)
		}
	}
	if c.RelevanceScore != 0.87 {
		t.Errorf("RelevanceScore: want 0.87, got %v", c.RelevanceScore)
	}
}

// -1 means no offsets, storing 0 would highlight the start of the document
func TestCreateCitationsOffsetSentinel(t *testing.T) {
	cases := []struct {
		name       string
		start, end *int
		wantStart  int
		wantEnd    int
	}{
		{"both present", intPtr(100), intPtr(500), 100, 500},
		{"a genuine zero start is preserved", intPtr(0), intPtr(400), 0, 400},
		{"both absent become -1", nil, nil, -1, -1},
		{"start alone is not enough", intPtr(100), nil, -1, -1},
		{"end alone is not enough", nil, intPtr(500), -1, -1},
		{"inverted range is rejected", intPtr(900), intPtr(100), -1, -1},
		{"empty range is rejected", intPtr(300), intPtr(300), -1, -1},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeCitationRepo{}
			svc := NewSourceCitationService(repo)

			err := svc.CreateCitations(context.Background(), citationRequest(requests.CitationPayload{
				DocumentID: "doc-1",
				StartChar:  tt.start,
				EndChar:    tt.end,
			}))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			c := repo.last()[0]
			if c.StartChar != tt.wantStart || c.EndChar != tt.wantEnd {
				t.Errorf("want [%d,%d), got [%d,%d)", tt.wantStart, tt.wantEnd, c.StartChar, c.EndChar)
			}
		})
	}
}

func TestCreateCitationsAssignsDistinctIDs(t *testing.T) {
	repo := &fakeCitationRepo{}
	svc := NewSourceCitationService(repo)

	err := svc.CreateCitations(context.Background(), citationRequest(
		requests.CitationPayload{DocumentID: "doc-1", Position: 0},
		requests.CitationPayload{DocumentID: "doc-1", Position: 1},
		requests.CitationPayload{DocumentID: "doc-2", Position: 2},
	))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	saved := repo.last()
	if len(saved) != 3 {
		t.Fatalf("want 3 citations, got %d", len(saved))
	}
	seen := map[string]bool{}
	for _, c := range saved {
		if seen[c.ID.String()] {
			t.Fatalf("duplicate citation id %s", c.ID)
		}
		seen[c.ID.String()] = true
	}
}

// every passage from one document must survive, each opens a different place
func TestCreateCitationsKeepsEveryPassageFromOneDocument(t *testing.T) {
	repo := &fakeCitationRepo{}
	svc := NewSourceCitationService(repo)

	err := svc.CreateCitations(context.Background(), citationRequest(
		requests.CitationPayload{DocumentID: "doc-1", StartChar: intPtr(0), EndChar: intPtr(100)},
		requests.CitationPayload{DocumentID: "doc-1", StartChar: intPtr(500), EndChar: intPtr(700)},
		requests.CitationPayload{DocumentID: "doc-1", StartChar: intPtr(900), EndChar: intPtr(950)},
	))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := len(repo.last()); got != 3 {
		t.Errorf("want 3 citations retained, got %d", got)
	}
}

func TestCreateCitationsRejectsMalformedMessageID(t *testing.T) {
	repo := &fakeCitationRepo{}
	svc := NewSourceCitationService(repo)

	err := svc.CreateCitations(context.Background(), &requests.CreateCitationsRequest{
		MessageID: "not-a-uuid",
		Citations: []requests.CitationPayload{{DocumentID: "doc-1"}},
	})
	if err == nil {
		t.Fatal("expected an error for a malformed message id")
	}
	if len(repo.batches) != 0 {
		t.Error("nothing should be written when the message id is invalid")
	}
}

func TestCreateCitationsWithNoPayloadsIsAccepted(t *testing.T) {
	repo := &fakeCitationRepo{}
	svc := NewSourceCitationService(repo)

	if err := svc.CreateCitations(context.Background(), citationRequest()); err != nil {
		t.Fatalf("an answer with no sources is valid, got error: %v", err)
	}
}

func TestCreateCitationsStoresValidTrace(t *testing.T) {
	repo := &fakeCitationRepo{}
	svc := NewSourceCitationService(repo)

	req := citationRequest(requests.CitationPayload{DocumentID: "doc-1"})
	req.Trace = json.RawMessage(`{"v":1}`)
	if err := svc.CreateCitations(context.Background(), req); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(repo.traces) != 1 || repo.traces[0] != `{"v":1}` {
		t.Fatalf("traces = %v", repo.traces)
	}
}

func TestCreateCitationsStoresTraceWithEmptyCitations(t *testing.T) {
	repo := &fakeCitationRepo{}
	svc := NewSourceCitationService(repo)

	req := citationRequest()
	req.Trace = json.RawMessage(`{"v":1,"abstained":true}`)
	if err := svc.CreateCitations(context.Background(), req); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(repo.traces) != 1 {
		t.Fatalf("trace must be stored even with no citations, got %v", repo.traces)
	}
}

func TestCreateCitationsDropsBadTraceButSavesCitations(t *testing.T) {
	big := `{"x":"` + strings.Repeat("a", models.MaxTraceBytes) + `"}`
	for name, trace := range map[string]string{
		"array":     `[1,2]`,
		"string":    `"x"`,
		"null":      `null`,
		"malformed": `{"a":`,
		"oversized": big,
	} {
		t.Run(name, func(t *testing.T) {
			repo := &fakeCitationRepo{}
			svc := NewSourceCitationService(repo)

			req := citationRequest(requests.CitationPayload{DocumentID: "doc-1"})
			req.Trace = json.RawMessage(trace)
			if err := svc.CreateCitations(context.Background(), req); err != nil {
				t.Fatalf("a bad trace must not fail the request: %v", err)
			}
			if len(repo.traces) != 0 {
				t.Errorf("bad trace was stored: %v", repo.traces)
			}
			if len(repo.last()) != 1 {
				t.Errorf("citations must still be saved, got %d", len(repo.last()))
			}
		})
	}
}

func TestCreateCitationsTraceStoreFailureIsNotFatal(t *testing.T) {
	repo := &fakeCitationRepo{traceErr: errors.New("db down")}
	svc := NewSourceCitationService(repo)

	req := citationRequest(requests.CitationPayload{DocumentID: "doc-1"})
	req.Trace = json.RawMessage(`{"v":1}`)
	if err := svc.CreateCitations(context.Background(), req); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCreateCitationsRequestBindsEmptyCitationsAndOptionalTrace(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for name, body := range map[string]string{
		"empty list with trace": `{"message_id":"` + messageID + `","citations":[],"trace":{"v":1}}`,
		"empty list no trace":   `{"message_id":"` + messageID + `","citations":[]}`,
	} {
		t.Run(name, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
			c.Request.Header.Set("Content-Type", "application/json")
			var req requests.CreateCitationsRequest
			if err := c.ShouldBindJSON(&req); err != nil {
				t.Fatalf("binding rejected %s: %v", body, err)
			}
		})
	}
}
