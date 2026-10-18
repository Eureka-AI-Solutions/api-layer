package models

import "testing"

func ptr[T any](v T) *T { return &v }

func TestRetrievalSettingsValidate(t *testing.T) {
	SetGenerationModels("openai/gpt-5, anthropic/claude-haiku-5.5")
	defer SetGenerationModels("")
	tests := []struct {
		name string
		s    *RetrievalSettings
		ok   bool
	}{
		{"nil", nil, true},
		{"empty", &RetrievalSettings{}, true},
		{"all valid", &RetrievalSettings{Candidates: ptr(30), TopN: ptr(6), Rerank: ptr(false), RelevanceCheck: ptr(true), Temperature: ptr(0.3)}, true},
		{"bounds low", &RetrievalSettings{Candidates: ptr(6), TopN: ptr(3), Temperature: ptr(0.0)}, true},
		{"bounds high", &RetrievalSettings{Candidates: ptr(100), TopN: ptr(12), Temperature: ptr(1.0)}, true},
		{"candidates low", &RetrievalSettings{Candidates: ptr(5)}, false},
		{"candidates high", &RetrievalSettings{Candidates: ptr(101)}, false},
		{"topN low", &RetrievalSettings{TopN: ptr(2)}, false},
		{"topN high", &RetrievalSettings{TopN: ptr(31)}, false},
		{"model allowed", &RetrievalSettings{GenerationModel: ptr("openai/gpt-5")}, true},
		{"model unlisted", &RetrievalSettings{GenerationModel: ptr("evil/model")}, false},
		{"temp low", &RetrievalSettings{Temperature: ptr(-0.1)}, false},
		{"temp high", &RetrievalSettings{Temperature: ptr(1.1)}, false},
		{"topN above candidates", &RetrievalSettings{Candidates: ptr(8), TopN: ptr(10)}, false},
		{"topN alone above default candidates is fine", &RetrievalSettings{TopN: ptr(12)}, true},
		{"candidates alone below default topN is fine", &RetrievalSettings{Candidates: ptr(6)}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.s.Validate(); (err == nil) != tt.ok {
				t.Fatalf("Validate() = %v, want ok=%v", err, tt.ok)
			}
		})
	}
}
