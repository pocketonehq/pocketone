// Package embedv1 is the llm.embed/v1 contract: a model turns texts into vectors, for search by meaning.
//
// A wire contract at /api/_c/llm.embed/v1. In pb_hooks it's $llm.embed.
package embedv1

//go:generate go run pocketone.dev/ext/contracts/cmd/contractgen

import (
	"context"

	"pocketone.dev/ext/contracts/types/llm/call/v1"

	"pocketone.dev/ext/extkit"
)

// Embed turns texts into vectors.
//
//contract:id llm.embed/v1
//contract:perm llm
//contract:js hooks
//contract:title AI models
//contract:allows Call AI models on the app's keys, which costs money (text, pictures, speech, transcription, music, video, embeddings), and see what every call cost and who made it
//contract:allows:read List the AI models, fetch finished music and video, and see what every call cost and who made it
type Embed interface {
	// Embed returns one vector per input text, in order.
	//
	//op: POST embed
	Embed(ctx context.Context, a extkit.Auth, in EmbedInput) (Result, error)
	// Models lists the embedding models of every provider in Settings → Extensions → LLM.
	//
	//op: GET models
	Models(ctx context.Context, a extkit.Auth, in llmcalltypesv1.ModelsInput) (llmcalltypesv1.Models, error)
}

// EmbedInput is the texts.
type EmbedInput struct {
	Model string   `json:"model"` // "provider/model", required
	Input []string `json:"input"`
	// Dimensions shortens the vectors, for models that allow it.
	Dimensions int                    `json:"dimensions,omitempty"`
	Options    llmcalltypesv1.Options `json:"options,omitempty"`
}

// Result is the vectors, one per input.
type Result struct {
	Vectors [][]float64          `json:"vectors"`
	Model   string               `json:"model"`
	Usage   llmcalltypesv1.Usage `json:"usage"`
}
