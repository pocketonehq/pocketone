package llm

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"pocketone.dev/ext/contracts/types/search/v1"

	"pocketone.dev/ext/contracts/types/llm/call/v1"

	llmc "pocketone.dev/ext/contracts/llm"
	alignv1 "pocketone.dev/ext/contracts/llm/align/v1"
	embedv1 "pocketone.dev/ext/contracts/llm/embed/v1"
	imagev1 "pocketone.dev/ext/contracts/llm/image/v1"
	musicv1 "pocketone.dev/ext/contracts/llm/music/v1"
	searchv1 "pocketone.dev/ext/contracts/llm/search/v1"
	speechv1 "pocketone.dev/ext/contracts/llm/speech/v1"
	textv1 "pocketone.dev/ext/contracts/llm/text/v1"
	transcribev1 "pocketone.dev/ext/contracts/llm/transcribe/v1"
	videov1 "pocketone.dev/ext/contracts/llm/video/v1"
	"pocketone.dev/ext/extkit"
)

// One service per contract, each over the router.

func badInput(msg string) error { return &extkit.Error{Code: "bad_request", Status: 400, Message: msg} }

// errStopped: a stream's receiver said stop.
var errStopped = errors.New("stopped")

type textService struct{ r *router }

var _ textv1.Text = textService{}

func checkText(in textv1.CompleteInput) error {
	if strings.TrimSpace(in.Prompt) == "" && len(in.Messages) == 0 {
		return badInput("give a prompt or messages")
	}
	if len(in.Schema) > 0 && !json.Valid(in.Schema) {
		return badInput("schema must be a JSON schema")
	}
	switch in.Reasoning {
	case "", "off", "low", "medium", "high":
	default:
		return badInput(`reasoning must be "", "off", "low", "medium" or "high"`)
	}
	return nil
}

func (s textService) answer(ctx context.Context, a extkit.Auth, op string, in textv1.CompleteInput, onDelta func(text, reasoning string) bool) (llmcalltypesv1.CompleteResult, error) {
	if err := checkText(in); err != nil {
		return llmcalltypesv1.CompleteResult{}, err
	}
	t, err := s.r.begin(ctx, a, llmcalltypesv1.KindText, op, in.Model, &in)
	if err != nil {
		return llmcalltypesv1.CompleteResult{}, err
	}
	in, passages, err := s.enrich(ctx, in)
	if err != nil {
		return llmcalltypesv1.CompleteResult{}, err
	}
	var streamed int // runes of text and reasoning sent so far
	counted := onDelta
	if onDelta != nil {
		counted = func(text, reasoning string) bool {
			streamed += utf8.RuneCountInString(text) + utf8.RuneCountInString(reasoning)
			return onDelta(text, reasoning)
		}
	}
	res, err := within(ctx, t, limitText, func(ctx context.Context) (llmcalltypesv1.CompleteResult, error) {
		return t.d.complete(ctx, t.model, in, counted)
	})
	res.Model = t.ref()
	res.Passages = passages
	stopped := errors.Is(err, errStopped)
	if err != nil && !stopped {
		// the caller went away, or the answer was cut off after it began: the provider billed what it produced
		if ctx.Err() != nil || streamed > 0 || isTimeout(err) {
			u := abandonedUsage(res.Usage, in, streamed)
			s.r.fillCostCached(context.WithoutCancel(ctx), t, &u)
		}
		return res, err
	}
	if stopped {
		res.StopReason = "cancelled"
	}
	res.Usage = abandonedUsage(res.Usage, in, streamed) // a stopped stream ends before the provider's usage
	s.r.fillCost(ctx, t, &res.Usage, used{})
	return res, nil
}

// abandonedUsage estimates the tokens of a call the provider reported no usage for (it sends usage last, so a
// stream that ended early has none): input from the request and output from what was streamed, about four
// characters a token, as Count estimates. Usage the provider reported is kept as it is.
func abandonedUsage(u llmcalltypesv1.Usage, in textv1.CompleteInput, streamed int) llmcalltypesv1.Usage {
	if u.InputTokens != 0 || u.OutputTokens != 0 {
		return u
	}
	n := utf8.RuneCountInString(in.Prompt) + utf8.RuneCountInString(in.System)
	for _, m := range in.Messages {
		n += utf8.RuneCountInString(m.Content) + 4
	}
	u.InputTokens = (n + 3) / 4
	u.OutputTokens = (streamed + 3) / 4
	return u
}

func isTimeout(err error) bool {
	var xe *extkit.Error
	return errors.As(err, &xe) && xe.Code == llmcalltypesv1.ErrTimeout.Code
}

// enrich adds the passages in.Enrich asks for after the prompt (or the last message, when there's no prompt).
func (s textService) enrich(ctx context.Context, in textv1.CompleteInput) (textv1.CompleteInput, []searchtypesv1.Hit, error) {
	if in.Enrich == nil {
		return in, nil, nil
	}
	last := -1
	query := in.Prompt
	if strings.TrimSpace(query) == "" {
		for i := len(in.Messages) - 1; i >= 0; i-- {
			if in.Messages[i].Role == "user" {
				last, query = i, in.Messages[i].Content
				break
			}
		}
	}
	text, passages, err := searchv1.Enrich(ctx, s.r.app, in.Enrich, query)
	if err != nil || text == "" {
		return in, passages, err
	}
	if last < 0 {
		in.Prompt += "\n\n" + text
		return in, passages, nil
	}
	msgs := append([]textv1.Message(nil), in.Messages...)
	msgs[last].Content += "\n\n" + text
	in.Messages = msgs
	return in, passages, nil
}

func (s textService) Complete(ctx context.Context, a extkit.Auth, in textv1.CompleteInput) (llmcalltypesv1.CompleteResult, error) {
	return s.answer(ctx, a, "complete", in, nil)
}

func (s textService) Stream(ctx context.Context, a extkit.Auth, in textv1.CompleteInput) (extkit.Stream, error) {
	if err := checkText(in); err != nil {
		return extkit.Stream{}, err
	}
	// only the model is checked here: the limits run where the answer does, off the JS VM (a $llm.onCall handler run
	// here, when page code starts a stream, would wait for its own VM)
	if _, err := s.r.resolve(llmcalltypesv1.KindText, in.Model); err != nil {
		return extkit.Stream{}, err // before the stream starts, as a plain error
	}
	subject := llmc.SubjectOf(ctx)
	return extkit.Stream{Run: func(ctx context.Context, send func(any) error) error {
		res, err := s.answer(llmc.WithSubject(ctx, subject), a, "stream", in, func(text, reasoning string) bool {
			if text == "" && reasoning == "" {
				return true
			}
			return send(textv1.Chunk{Text: text, Reasoning: reasoning}) == nil
		})
		if err != nil {
			return err
		}
		_ = send(textv1.Chunk{Done: true, Result: &res})
		return nil
	}}, nil
}

// Count estimates: about four characters a token (no provider here counts without charging).
func (s textService) Count(_ context.Context, _ extkit.Auth, in textv1.CountInput) (textv1.CountResult, error) {
	n := utf8.RuneCountInString(in.Text) + utf8.RuneCountInString(in.System)
	for _, m := range in.Messages {
		n += utf8.RuneCountInString(m.Content) + 4
	}
	return textv1.CountResult{Tokens: (n + 3) / 4}, nil
}

func (s textService) Models(ctx context.Context, _ extkit.Auth, in llmcalltypesv1.ModelsInput) (llmcalltypesv1.Models, error) {
	return s.r.models(ctx, llmcalltypesv1.KindText, in)
}

type imageService struct{ r *router }

var _ imagev1.Image = imageService{}

func (s imageService) Generate(ctx context.Context, a extkit.Auth, in imagev1.GenerateInput) (imagev1.Result, error) {
	if strings.TrimSpace(in.Prompt) == "" {
		return imagev1.Result{}, badInput("give a prompt")
	}
	t, err := s.r.begin(ctx, a, llmcalltypesv1.KindImage, "generate", in.Model, &in)
	if err != nil {
		return imagev1.Result{}, err
	}
	res, err := within(ctx, t, limitImage, func(ctx context.Context) (imagev1.Result, error) {
		return t.d.image(ctx, t.model, in)
	})
	res.Model = t.ref()
	if res.Files == nil {
		res.Files = []llmcalltypesv1.File{}
	}
	if err != nil {
		return res, err
	}
	s.r.fillCost(ctx, t, &res.Usage, used{files: len(res.Files)})
	return res, nil
}

func (s imageService) Models(ctx context.Context, _ extkit.Auth, in llmcalltypesv1.ModelsInput) (llmcalltypesv1.Models, error) {
	return s.r.models(ctx, llmcalltypesv1.KindImage, in)
}

type speechService struct{ r *router }

var _ speechv1.Speech = speechService{}

func (s speechService) Speak(ctx context.Context, a extkit.Auth, in speechv1.SpeakInput) (speechv1.Result, error) {
	if strings.TrimSpace(in.Text) == "" {
		return speechv1.Result{}, badInput("give the text to say")
	}
	if in.Reference != nil {
		if len(in.Reference.Audio.Data) == 0 {
			return speechv1.Result{}, badInput("give the reference clip's data")
		}
		if strings.TrimSpace(in.Instructions) != "" {
			return speechv1.Result{}, badInput("a cloned voice takes no instructions: its delivery comes from the reference clip")
		}
	}
	t, err := s.r.begin(ctx, a, llmcalltypesv1.KindSpeech, "speak", in.Model, &in)
	if err != nil {
		return speechv1.Result{}, err
	}
	res, err := within(ctx, t, limitSpeech, func(ctx context.Context) (speechv1.Result, error) {
		return t.d.speak(ctx, t.model, in)
	})
	res.Model = t.ref()
	if err != nil {
		return res, err
	}
	s.r.fillCost(ctx, t, &res.Usage, used{chars: utf8.RuneCountInString(in.Text)})
	return res, nil
}

func (s speechService) Voices(ctx context.Context, _ extkit.Auth, in speechv1.VoicesInput) (speechv1.VoiceList, error) {
	t, err := s.r.resolve(llmcalltypesv1.KindSpeech, in.Model)
	if err != nil {
		return speechv1.VoiceList{}, err
	}
	vs, err := within(ctx, t, limitList, func(ctx context.Context) ([]speechv1.Voice, error) {
		return t.d.voices(ctx, t.model)
	})
	if vs == nil {
		vs = []speechv1.Voice{}
	}
	return speechv1.VoiceList{Voices: vs}, err
}

func (s speechService) Models(ctx context.Context, _ extkit.Auth, in llmcalltypesv1.ModelsInput) (llmcalltypesv1.Models, error) {
	return s.r.models(ctx, llmcalltypesv1.KindSpeech, in)
}

type transcribeService struct{ r *router }

var _ transcribev1.Transcribe = transcribeService{}

func (s transcribeService) Transcribe(ctx context.Context, a extkit.Auth, in transcribev1.TranscribeInput) (transcribev1.Result, error) {
	if len(in.Audio.Data) == 0 {
		return transcribev1.Result{}, badInput("give the audio's data")
	}
	t, err := s.r.begin(ctx, a, llmcalltypesv1.KindTranscribe, "transcribe", in.Model, &in)
	if err != nil {
		return transcribev1.Result{}, err
	}
	res, err := within(ctx, t, limitTranscribe, func(ctx context.Context) (transcribev1.Result, error) {
		return t.d.transcribe(ctx, t.model, in)
	})
	res.Model = t.ref()
	if err != nil {
		return res, err
	}
	s.r.fillCost(ctx, t, &res.Usage, used{})
	return res, nil
}

func (s transcribeService) Models(ctx context.Context, _ extkit.Auth, in llmcalltypesv1.ModelsInput) (llmcalltypesv1.Models, error) {
	return s.r.models(ctx, llmcalltypesv1.KindTranscribe, in)
}

type embedService struct{ r *router }

var _ embedv1.Embed = embedService{}

func (s embedService) Embed(ctx context.Context, a extkit.Auth, in embedv1.EmbedInput) (embedv1.Result, error) {
	if len(in.Input) == 0 {
		return embedv1.Result{}, badInput("give the texts to embed")
	}
	t, err := s.r.begin(ctx, a, llmcalltypesv1.KindEmbed, "embed", in.Model, &in)
	if err != nil {
		return embedv1.Result{}, err
	}
	res, err := within(ctx, t, limitEmbed, func(ctx context.Context) (embedv1.Result, error) {
		return t.d.embed(ctx, t.model, in)
	})
	res.Model = t.ref()
	if res.Vectors == nil {
		res.Vectors = [][]float64{}
	}
	if err != nil {
		return res, err
	}
	s.r.fillCost(ctx, t, &res.Usage, used{})
	return res, nil
}

func (s embedService) Models(ctx context.Context, _ extkit.Auth, in llmcalltypesv1.ModelsInput) (llmcalltypesv1.Models, error) {
	return s.r.models(ctx, llmcalltypesv1.KindEmbed, in)
}

type alignService struct{ r *router }

var _ alignv1.Align = alignService{}

func (s alignService) Align(ctx context.Context, a extkit.Auth, in alignv1.AlignInput) (alignv1.Result, error) {
	if len(in.Audio.Data) == 0 {
		return alignv1.Result{}, badInput("give the audio's data")
	}
	if strings.TrimSpace(in.Text) == "" {
		return alignv1.Result{}, badInput("give the text spoken in the audio")
	}
	switch in.Mode {
	case "", "speech", "lyrics":
	default:
		return alignv1.Result{}, badInput(`mode must be "speech" or "lyrics"`)
	}
	t, err := s.r.begin(ctx, a, llmcalltypesv1.KindAlign, "align", in.Model, &in)
	if err != nil {
		return alignv1.Result{}, err
	}
	res, err := within(ctx, t, limitAlign, func(ctx context.Context) (alignv1.Result, error) {
		return t.d.align(ctx, t.model, in)
	})
	res.Model = t.ref()
	if err != nil {
		return res, err
	}
	s.r.fillCost(ctx, t, &res.Usage, used{})
	return res, nil
}

func (s alignService) Models(ctx context.Context, _ extkit.Auth, in llmcalltypesv1.ModelsInput) (llmcalltypesv1.Models, error) {
	return s.r.models(ctx, llmcalltypesv1.KindAlign, in)
}

// jobService is music and video: the same job operations for kind.
type jobService struct {
	r    *router
	kind string
}

func (s jobService) create(ctx context.Context, a extkit.Auth, model, wait string, in jobInput) (llmcalltypesv1.Job, error) {
	if strings.TrimSpace(in.Prompt) == "" {
		return llmcalltypesv1.Job{}, badInput("give a prompt")
	}
	t, err := s.r.begin(ctx, a, s.kind, "create", model, &in)
	if err != nil {
		return llmcalltypesv1.Job{}, err
	}
	j, err := within(ctx, t, limitJobStart, func(ctx context.Context) (llmcalltypesv1.Job, error) {
		return t.d.startJob(ctx, s.kind, t.model, in)
	})
	if err != nil {
		return llmcalltypesv1.Job{}, err
	}
	j.ID, j.Model = jobID(t.p, j.ID), t.ref()
	t.c.job = j.ID // so get can fill in its cost once it's done
	j, err = s.r.waitJob(ctx, t, s.kind, j, wait)
	if err == nil && j.Status == llmcalltypesv1.JobDone {
		s.r.fillCost(ctx, t, &j.Usage, used{files: len(j.Files)})
	} else {
		s.r.record(ctx, t.c, j.Usage, "") // counted as a call now; a job's cost is known only once it's done
	}
	return j, err
}

func (s jobService) get(ctx context.Context, in llmcalltypesv1.JobRef) (llmcalltypesv1.Job, error) {
	t, pid, err := s.r.job(in.ID)
	if err != nil {
		return llmcalltypesv1.Job{}, err
	}
	j, err := within(ctx, t, limitJobFollow, func(ctx context.Context) (llmcalltypesv1.Job, error) {
		return t.d.getJob(ctx, s.kind, pid)
	})
	if err != nil {
		return llmcalltypesv1.Job{}, err
	}
	j.ID = in.ID
	s.r.settleJob(ctx, t, in.ID, &j)
	return j, nil
}

func (s jobService) content(ctx context.Context, in llmcalltypesv1.ContentInput) (llmcalltypesv1.File, error) {
	t, pid, err := s.r.job(in.ID)
	if err != nil {
		return llmcalltypesv1.File{}, err
	}
	return within(ctx, t, limitJobFollow, func(ctx context.Context) (llmcalltypesv1.File, error) {
		return t.d.jobContent(ctx, s.kind, pid, in.Index)
	})
}

type musicService struct{ jobService }

var _ musicv1.Music = musicService{}

func (s musicService) Create(ctx context.Context, a extkit.Auth, in musicv1.CreateInput) (llmcalltypesv1.Job, error) {
	return s.create(ctx, a, in.Model, in.Wait, jobInput{Prompt: in.Prompt, Lyrics: in.Lyrics, Seconds: in.Seconds, Options: in.Options})
}
func (s musicService) Get(ctx context.Context, _ extkit.Auth, in llmcalltypesv1.JobRef) (llmcalltypesv1.Job, error) {
	return s.get(ctx, in)
}
func (s musicService) Content(ctx context.Context, _ extkit.Auth, in llmcalltypesv1.ContentInput) (llmcalltypesv1.File, error) {
	return s.content(ctx, in)
}
func (s musicService) Models(ctx context.Context, _ extkit.Auth, in llmcalltypesv1.ModelsInput) (llmcalltypesv1.Models, error) {
	return s.r.models(ctx, llmcalltypesv1.KindMusic, in)
}

type videoService struct{ jobService }

var _ videov1.Video = videoService{}

func (s videoService) Create(ctx context.Context, a extkit.Auth, in videov1.CreateInput) (llmcalltypesv1.Job, error) {
	return s.create(ctx, a, in.Model, in.Wait, jobInput{Prompt: in.Prompt, Seconds: in.Seconds, Size: in.Size, AspectRatio: in.AspectRatio,
		Image: in.Image, Options: in.Options})
}
func (s videoService) Get(ctx context.Context, _ extkit.Auth, in llmcalltypesv1.JobRef) (llmcalltypesv1.Job, error) {
	return s.get(ctx, in)
}
func (s videoService) Content(ctx context.Context, _ extkit.Auth, in llmcalltypesv1.ContentInput) (llmcalltypesv1.File, error) {
	return s.content(ctx, in)
}
func (s videoService) Models(ctx context.Context, _ extkit.Auth, in llmcalltypesv1.ModelsInput) (llmcalltypesv1.Models, error) {
	return s.r.models(ctx, llmcalltypesv1.KindVideo, in)
}
