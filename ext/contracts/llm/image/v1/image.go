// Package imagev1 is the llm.image/v1 contract: a model makes pictures from a prompt, and from reference pictures.
//
// A wire contract at /api/_c/llm.image/v1. In pb_hooks it's $llm.image.
package imagev1

//go:generate go run pocketone.dev/ext/contracts/cmd/contractgen

import (
	"context"

	"pocketone.dev/ext/contracts/types/llm/call/v1"

	"pocketone.dev/ext/extkit"
)

// Image makes pictures.
//
//contract:id llm.image/v1
//contract:perm llm
//contract:js hooks
//contract:title AI models
//contract:allows Call AI models on the app's keys, which costs money (text, pictures, speech, transcription, music, video, embeddings), and see what every call cost and who made it
//contract:allows:read List the AI models, fetch finished music and video, and see what every call cost and who made it
type Image interface {
	// Generate makes pictures from a prompt, and from the reference pictures it's given.
	//
	//op: POST generate
	Generate(ctx context.Context, a extkit.Auth, in GenerateInput) (Result, error)
	// Models lists the image models of every provider in Settings → Extensions → LLM.
	//
	//op: GET models
	Models(ctx context.Context, a extkit.Auth, in llmcalltypesv1.ModelsInput) (llmcalltypesv1.Models, error)
}

// GenerateInput is what to draw.
type GenerateInput struct {
	Model  string `json:"model"` // "provider/model", required
	Prompt string `json:"prompt"`
	N      int    `json:"n,omitempty"`    // how many (default 1)
	Size   string `json:"size,omitempty"` // "1024x1024"
	// AspectRatio is "16:9", "1:1"... for models that take one instead of a size.
	AspectRatio string `json:"aspectRatio,omitempty"`
	// References are pictures the model draws from: one to change as the prompt says, or one whose style and
	// characters a new scene keeps ("same style and characters; show them ..."). Only a model whose ModelInfo lists
	// llmcalltypesv1.FeatureReferenceImages takes them; any other answers not_supported or the provider's own error.
	References []llmcalltypesv1.File  `json:"references,omitempty"`
	Options    llmcalltypesv1.Options `json:"options,omitempty"`
}

// Result is the pictures made.
type Result struct {
	Files []llmcalltypesv1.File `json:"files"`
	Model string                `json:"model"`
	Usage llmcalltypesv1.Usage  `json:"usage"`
}
