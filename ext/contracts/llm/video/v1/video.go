// Package videov1 is the llm.video/v1 contract: a model makes a video from a prompt (and a first frame). Like music
// it's a job: create starts it (or waits for it, with wait), get follows it, content fetches its files.
//
// A wire contract at /api/_c/llm.video/v1. In pb_hooks it's $llm.video.
package videov1

//go:generate go run pocketone.dev/ext/contracts/cmd/contractgen

import (
	"context"

	"pocketone.dev/ext/contracts/types/llm/call/v1"

	"pocketone.dev/ext/extkit"
)

// Video makes videos.
//
//contract:id llm.video/v1
//contract:perm llm
//contract:js hooks
//contract:title AI models
//contract:allows Call AI models on the app's keys, which costs money (text, pictures, speech, transcription, music, video, embeddings), and see what every call cost and who made it
//contract:allows:read List the AI models, fetch finished music and video, and see what every call cost and who made it
type Video interface {
	// Create starts making a video. With Wait it returns once the job is done (or failed); otherwise at once, to
	// follow with Get. A done job lists how many files it made (Outputs); Content fetches each.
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
	// Models lists the video models of every provider in Settings → Extensions → LLM.
	//
	//op: GET models
	Models(ctx context.Context, a extkit.Auth, in llmcalltypesv1.ModelsInput) (llmcalltypesv1.Models, error)
}

// CreateInput is the video to make.
type CreateInput struct {
	Model  string `json:"model"` // "provider/model", required
	Prompt string `json:"prompt"`
	// Image is a first frame to start from, for models that take one.
	Image   *llmcalltypesv1.File `json:"image,omitempty"`
	Seconds float64              `json:"seconds,omitempty"`
	Size    string               `json:"size,omitempty"` // "1280x720"
	// AspectRatio is "16:9", "9:16"... for models that take one instead of a size.
	AspectRatio string `json:"aspectRatio,omitempty"`
	// Wait is how long to wait for the job, as a duration ("10m"); "" returns at once.
	Wait    string                 `json:"wait,omitempty"`
	Options llmcalltypesv1.Options `json:"options,omitempty"`
}
