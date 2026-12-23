// Package textv1 is the llm.text/v1 contract: a language model answers a prompt or a conversation. Each call names
// its model as provider/model ("vultr/glm-5.2"), a provider being one the app's admins added in Settings → Extensions → LLM.
//
// A wire contract at /api/_c/llm.text/v1. In pb_hooks it's $llm.text.
package textv1

//go:generate go run pocketone.dev/ext/contracts/cmd/contractgen

import (
	"context"
	"encoding/json"

	"pocketone.dev/ext/contracts/types/llm/call/v1"

	"pocketone.dev/ext/extkit"
)

// Text answers prompts with a language model.
//
//contract:id llm.text/v1
//contract:perm llm
//contract:js hooks
//contract:title AI models
//contract:allows Call AI models on the app's keys, which costs money (text, pictures, speech, transcription, music, video, embeddings), and see what every call cost and who made it
//contract:allows:read List the AI models, fetch finished music and video, and see what every call cost and who made it
type Text interface {
	// Complete answers a prompt or a conversation.
	//
	//op: POST complete
	Complete(ctx context.Context, a extkit.Auth, in CompleteInput) (llmcalltypesv1.CompleteResult, error)
	// Stream answers like Complete, sending the answer as it's written: a chunk with text (or reasoning) for each
	// piece, then one with done and the whole result.
	//
	//op: POST stream
	Stream(ctx context.Context, a extkit.Auth, in CompleteInput) (extkit.Stream, error)
	// Count says about how many tokens a text or a conversation is, for budgeting what to send.
	//
	//op: POST count read
	Count(ctx context.Context, a extkit.Auth, in CountInput) (CountResult, error)
	// Models lists the text models of every provider in Settings → Extensions → LLM.
	//
	//op: GET models
	Models(ctx context.Context, a extkit.Auth, in llmcalltypesv1.ModelsInput) (llmcalltypesv1.Models, error)
}

// CompleteInput is a prompt: Prompt, or Messages for a conversation (Prompt is then added as the last user message).
type CompleteInput struct {
	// Model is "provider/model" (required).
	Model    string    `json:"model"`
	System   string    `json:"system,omitempty"`
	Prompt   string    `json:"prompt,omitempty"`
	Messages []Message `json:"messages,omitempty"`
	// Schema, when set, is a JSON schema the answer must match; the result's Data is then the parsed answer.
	Schema json.RawMessage `json:"schema,omitempty"`
	// MaxTokens caps the answer's length, thinking included (0: the provider's default).
	MaxTokens   int      `json:"maxTokens,omitempty"`
	Temperature *float64 `json:"temperature,omitempty"` // nil: the provider's default
	Stop        []string `json:"stop,omitempty"`
	// Reasoning is how much a reasoning model thinks first: "" (its default), "off", "low" or "high". A model that
	// doesn't reason ignores it.
	Reasoning string                 `json:"reasoning,omitempty"`
	Options   llmcalltypesv1.Options `json:"options,omitempty"`
	// Enrich adds the best passages from the app's search buckets after the prompt (search/v1).
	Enrich *llmcalltypesv1.Enrich `json:"enrich,omitempty"`
}

// Message is one turn of a conversation.
type Message struct {
	Role    string `json:"role"` // system, user or assistant
	Content string `json:"content"`
}

// Chunk is one entry of a streamed answer: a piece of text (or of reasoning) as it's written, or, last, done with the
// whole result.
type Chunk struct {
	Text      string                         `json:"text,omitempty"`
	Reasoning string                         `json:"reasoning,omitempty"`
	Done      bool                           `json:"done,omitempty"`
	Result    *llmcalltypesv1.CompleteResult `json:"result,omitempty"`
}

// CountInput is a text, or a conversation as a call would send it.
type CountInput struct {
	Model    string    `json:"model,omitempty"` // optional: the count is an estimate either way
	Text     string    `json:"text,omitempty"`
	System   string    `json:"system,omitempty"`
	Messages []Message `json:"messages,omitempty"`
}

// CountResult is a token count. Exact is false when it's an estimate (about four characters a token).
type CountResult struct {
	Tokens int  `json:"tokens"`
	Exact  bool `json:"exact"`
}
