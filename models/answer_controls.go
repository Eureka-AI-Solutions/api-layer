package models

const (
	DefaultRetrievalFocus = "auto"
	DefaultAnswerStyle    = "standard"
)

type AnswerControlOption struct {
	Value   string `json:"value"`
	Label   string `json:"label"`
	BestFor string `json:"bestFor"`
}

var RetrievalFocusOptions = []AnswerControlOption{
	{"auto", "Auto", "Let the system pick based on your question."},
	{"pinpoint", "Pinpoint a fact", "One specific definition or statement, matched by meaning."},
	{"exact", "Exact terms + meaning", "Names, numbers, codes or exact phrases: keyword and meaning search combined."},
	{"conceptual", "Explain a concept", "How or why something works - ideas spread across sections."},
	{"compare", "Compare & connect", "Weighing two topics, or combining facts across documents."},
	{"summary", "Whole document", "What a document is about overall - its purpose, main points."},
	{"web", "Search the web", "Something outside your uploaded material."},
}

var AnswerStyleOptions = []AnswerControlOption{
	{"standard", "Standard", "A direct, grounded answer."},
	{"socratic", "Socratic", "Guides you with questions instead of giving the answer outright."},
	{"brief", "Brief", "Just the answer, no elaboration."},
	{"deep", "Walk me through it", "Step by step, with terms defined and an example."},
	{"exam", "Exam prep", "The answer, then a few self-check questions to test yourself."},
}

// IsValidRetrievalFocus reports whether v is empty (the default) or a known focus value.
func IsValidRetrievalFocus(v string) bool {
	return v == "" || optionExists(RetrievalFocusOptions, v)
}

// IsValidAnswerStyle reports whether v is empty (the default) or a known style value.
func IsValidAnswerStyle(v string) bool {
	return v == "" || optionExists(AnswerStyleOptions, v)
}

func optionExists(options []AnswerControlOption, v string) bool {
	for _, o := range options {
		if o.Value == v {
			return true
		}
	}
	return false
}

func NormalizeRetrievalFocus(v string) string {
	if v == "" {
		return DefaultRetrievalFocus
	}
	return v
}

func NormalizeAnswerStyle(v string) string {
	if v == "" {
		return DefaultAnswerStyle
	}
	return v
}
