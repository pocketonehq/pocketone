// Package transcribev1 is the llm.transcribe/v1 contract: a model writes down what's said in audio.
//
// A wire contract at /api/_c/llm.transcribe/v1. In pb_hooks it's $llm.transcribe.
package transcribev1

//go:generate go run pocketone.dev/ext/contracts/cmd/contractgen

import (
	"context"

	"pocketone.dev/ext/contracts/types/llm/call/v1"

	"pocketone.dev/ext/extkit"
)

// Transcribe turns audio into text.
//
//contract:id llm.transcribe/v1
//contract:perm llm
//contract:js hooks
//contract:title AI models
//contract:allows Call AI models on the app's keys, which costs money (text, pictures, speech, transcription, music, video, embeddings), and see what every call cost and who made it
//contract:allows:read List the AI models, fetch finished music and video, and see what every call cost and who made it
type Transcribe interface {
	// Transcribe writes down what's said in the audio.
	//
	//op: POST transcribe
	Transcribe(ctx context.Context, a extkit.Auth, in TranscribeInput) (Result, error)
	// Models lists the transcription models of every provider in Settings → Extensions → LLM.
	//
	//op: GET models
	Models(ctx context.Context, a extkit.Auth, in llmcalltypesv1.ModelsInput) (llmcalltypesv1.Models, error)
}

// TranscribeInput is the audio, with hints.
type TranscribeInput struct {
	Model string              `json:"model"` // "provider/model", required
	Audio llmcalltypesv1.File `json:"audio"` // its Name's extension (story.mp3) or Type tells the provider the format
	// Language is the spoken language as an ISO code ("en"), when known; empty lets the model tell.
	Language string `json:"language,omitempty"`
	// Prompt is text that helps the model (names, words it might not know), for models that take one.
	Prompt  string                 `json:"prompt,omitempty"`
	Options llmcalltypesv1.Options `json:"options,omitempty"`
}

// Result is what was said.
type Result struct {
	Text     string               `json:"text"`
	Language string               `json:"language,omitempty"`
	Model    string               `json:"model"`
	Usage    llmcalltypesv1.Usage `json:"usage"`
}
