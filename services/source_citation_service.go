package services

import (
	"context"
	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/repo/repo_interfaces"
	"github.com/google/uuid"
)

type SourceCitationService struct {
	citationRepo repo_interfaces.SourceCitationInterface
}

func NewSourceCitationService(citationRepo repo_interfaces.SourceCitationInterface) *SourceCitationService {
	return &SourceCitationService{citationRepo: citationRepo}
}

func (s *SourceCitationService) CreateCitations(ctx context.Context, req *requests.CreateCitationsRequest) error {
	msgID, err := uuid.Parse(req.MessageID)
	if err != nil {
		return err
	}

	citations := make([]*models.SourceCitation, len(req.Citations))
	for i, c := range req.Citations {
		// -1 marks "no offset available" so the client can tell a genuine
		// offset of 0 apart from a chunk that was indexed without offsets.
		startChar, endChar := -1, -1
		if c.StartChar != nil && c.EndChar != nil && *c.EndChar > *c.StartChar {
			startChar, endChar = *c.StartChar, *c.EndChar
		}

		citations[i] = &models.SourceCitation{
			ID:              uuid.New(),
			MessageID:       msgID,
			DocumentID:      c.DocumentID,
			DocumentName:    c.DocumentName,
			ChunkContent:    c.ChunkContent,
			RelevanceScore:  c.RelevanceScore,
			ConfidenceScore: c.RelevanceScore, // Use relevance as confidence
			Position:        c.Position,
			ChunkID:         c.ChunkID,
			StartChar:       startChar,
			EndChar:         endChar,
			Page:            c.Page,
			SectionPath:     c.SectionPath,
		}
	}

	return s.citationRepo.CreateBatch(ctx, citations)
}

func (s *SourceCitationService) GetByMessageID(ctx context.Context, messageID string) ([]*models.SourceCitation, error) {
	return s.citationRepo.GetByMessageID(ctx, messageID)
}
