// Package musicv1 is the llm.music/v1 contract: a model makes music from a prompt (and lyrics). Music takes a while,
// so it's a job: create starts it (or waits for it, with wait), get follows it, content fetches its files.
//
// A wire contract at /api/_c/llm.music/v1. In pb_hooks it's $llm.music.
package musicv1

//go:generate go run pocketone.dev/ext/contracts/cmd/contractgen

import (
	"context"

	"pocketone.dev/ext/contracts/types/llm/call/v1"

	"pocketone.dev/ext/extkit"
)

// Music makes music.
//
//contract:id llm.music/v1
//contract:perm llm
//contract:js hooks
//contract:title AI models
//contract:allows Call AI models on the app's keys, which costs money (text, pictures, speech, transcription, music, video, embeddings), and see what every call cost and who made it
//contract:allows:read List the AI models, fetch finished music and video, and see what every call cost and who made it
type Music interface {
	// Create starts making music. With Wait it returns once the job is done (or failed), its files included;
	// otherwise at once, to follow with Get.
	//
	//op: POST create
	Create(ctx context.Context, a extkit.Auth, in CreateInput) (llmcalltypesv1.Job, error)
	// Get says how a job is going.
	//
	//op: POST get read
	Get(ctx context.Context, a extkit.Auth, in llmcalltypesv1.JobRef) (llmcalltypesv1.Job, error)
	// Content fetches one of a done job's files.
	//
	//op: POST content read
	Content(ctx context.Context, a extkit.Auth, in llmcalltypesv1.ContentInput) (llmcalltypesv1.File, error)
	// Models lists the music models of every provider in Settings → Extensions → LLM.
	//
	//op: GET models
	Models(ctx context.Context, a extkit.Auth, in llmcalltypesv1.ModelsInput) (llmcalltypesv1.Models, error)
}

// CreateInput is the music to make.
type CreateInput struct {
	Model  string `json:"model"`  // "provider/model", required
	Prompt string `json:"prompt"` // the style: "gentle lullaby, music box and soft strings"
	Lyrics string `json:"lyrics,omitempty"`
	// Seconds is how long (the provider's default when 0).
	Seconds float64 `json:"seconds,omitempty"`
	// Wait is how long to wait for the job, as a duration ("5m"); "" returns at once.
	Wait    string                 `json:"wait,omitempty"`
	Options llmcalltypesv1.Options `json:"options,omitempty"`
}
