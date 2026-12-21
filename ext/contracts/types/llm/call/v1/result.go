package llmcalltypesv1

import (
	"encoding/json"

	"pocketone.dev/ext/contracts/types/search/v1"
)

// CompleteResult is the model's answer.
type CompleteResult struct {
	Text string          `json:"text"`
	Data json.RawMessage `json:"data,omitempty"` // the parsed answer, when a Schema was given
	// Reasoning is the model's thinking, when the provider returns it separately.
	Reasoning  string `json:"reasoning,omitempty"`
	StopReason string `json:"stopReason,omitempty"` // "stop", "length" or "cancelled"
	Model      string `json:"model"`                // the provider/model that answered
	Usage      Usage  `json:"usage"`
	// Passages are what Enrich added to the prompt, best first (cite them, or show where the answer came from).
	Passages []searchtypesv1.Hit `json:"passages,omitempty"`
}
