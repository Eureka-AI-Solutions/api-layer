package models

import (
	"bytes"
	"encoding/json"
)

const MaxTraceBytes = 32 * 1024

// Trace is a stored JSON object; an absent trace serializes as {} rather than null.
type Trace json.RawMessage

func (t Trace) MarshalJSON() ([]byte, error) {
	if len(t) == 0 {
		return []byte("{}"), nil
	}
	return t, nil
}

func (t *Trace) UnmarshalJSON(data []byte) error {
	*t = append((*t)[:0], data...)
	return nil
}

func ValidTrace(raw []byte) bool {
	raw = bytes.TrimSpace(raw)
	return len(raw) > 0 && len(raw) <= MaxTraceBytes && raw[0] == '{' && json.Valid(raw)
}
