package models

import (
	"errors"
	"strings"
)

const (
	MinCandidates = 6
	MaxCandidates = 100
	MinTopN       = 3
	MaxTopN       = 30
	MinTemp       = 0.0
	MaxTemp       = 1.0
)

// RetrievalSettings is the sparse per-message override; a nil field means "not set" and the worker decides the default.
type RetrievalSettings struct {
	Candidates      *int     `json:"candidates,omitempty"`
	TopN            *int     `json:"topN,omitempty"`
	Rerank          *bool    `json:"rerank,omitempty"`
	RelevanceCheck  *bool    `json:"relevanceCheck,omitempty"`
	Temperature     *float64 `json:"temperature,omitempty"`
	GenerationModel *string  `json:"generationModel,omitempty"`
}

// GenerationModels is the allow-list of OpenRouter model ids a user may pick per message; empty disables the picker.
var GenerationModels []string

func SetGenerationModels(csv string) {
	GenerationModels = nil
	for _, m := range strings.Split(csv, ",") {
		if m = strings.TrimSpace(m); m != "" {
			GenerationModels = append(GenerationModels, m)
		}
	}
}

func GenerationModelOptions() []AnswerControlOption {
	options := make([]AnswerControlOption, 0, len(GenerationModels))
	for _, m := range GenerationModels {
		options = append(options, AnswerControlOption{Value: m, Label: m})
	}
	return options
}

func generationModelAllowed(model string) bool {
	for _, m := range GenerationModels {
		if m == model {
			return true
		}
	}
	return false
}

func (s *RetrievalSettings) Validate() error {
	if s == nil {
		return nil
	}
	if s.Candidates != nil && (*s.Candidates < MinCandidates || *s.Candidates > MaxCandidates) {
		return errors.New("candidates out of range")
	}
	if s.TopN != nil && (*s.TopN < MinTopN || *s.TopN > MaxTopN) {
		return errors.New("topN out of range")
	}
	if s.Temperature != nil && (*s.Temperature < MinTemp || *s.Temperature > MaxTemp) {
		return errors.New("temperature out of range")
	}
	if s.Candidates != nil && s.TopN != nil && *s.TopN > *s.Candidates {
		return errors.New("topN exceeds candidates")
	}
	if s.GenerationModel != nil && !generationModelAllowed(*s.GenerationModel) {
		return errors.New("generation model not allowed")
	}
	return nil
}
