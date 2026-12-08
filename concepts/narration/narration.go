package narration

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/concept"
	"app/services"
	"app/tts"
)

var Spec = concept.Spec{
	Name:    "Narration",
	Types:   []string{"Item"},
	Purpose: "Listen to an article instead of reading it.",
	State: `recording: Item -> Recording
status: Recording -> generating | ready | failed
timing: Recording -> Paragraph -> Seconds`,
	Actions: []concept.Action{
		{Func: Narrate, Summary: "Starts making a recording of an article, or reuses the one it already has."},
		{Func: Forget, Summary: "Drops the recording for an article, stopping it first if it's still being made."},
	},
	Principles: []concept.Principle{
		{ID: "listen", Says: "After you ask to listen to an article, it starts playing within seconds, even before the whole recording is made."},
		{ID: "again", Says: "Once an article has been narrated, listening again plays straight away without making a new recording."},
		{ID: "failed", Says: "If a recording can't be made, the article says so and you can try again."},
	},
}

const (
	Generating = "generating"
	Ready      = "ready"
	Failed     = "failed"
)

// Narration links an item to its recording on the text-to-speech service,
// which keeps the audio itself.
type Narration struct {
	ID        int64     `json:"id"`
	ItemID    int64     `json:"item_id"`
	JobID     string    `json:"job_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Recording is a narration as listeners see it.
type Recording struct {
	Status   string       `json:"status"`
	Problem  string       `json:"problem"`
	AudioURL string       `json:"audioUrl"`
	Timings  []tts.Timing `json:"timings"`
}

type Narrated struct {
	Item int64
}

type Forgotten struct {
	Item int64
}

// Narrate records the paragraphs, in order, with segment IDs "0", "1" and so
// on, so the reader can follow along paragraph by paragraph.
func Narrate(ctx context.Context, item int64, title string, paragraphs []string) (Recording, error) {
	segments := make([]tts.Segment, len(paragraphs))
	for i, text := range paragraphs {
		segments[i] = tts.Segment{ID: strconv.Itoa(i), Text: text}
	}

	job, err := services.From(ctx).TTS.Generate(ctx, "read-later:"+strconv.FormatInt(item, 10), title, segments)
	if err != nil {
		return Recording{}, err
	}

	if _, _, err := model.UpdateOrCreate[Narration](ctx, db.Values{"item_id": item}, db.Values{"job_id": job.ID}); err != nil {
		return Recording{}, err
	}

	return recording(job), event.Dispatch(ctx, Narrated{Item: item})
}

// Forget stops any recording still being made, so a forgotten narration
// doesn't keep the service busy. A service that can't be reached doesn't
// stop the forgetting...
func Forget(ctx context.Context, item int64) error {
	narration, err := model.Query[Narration]().WhereEq("item_id", item).First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	if err := services.From(ctx).TTS.Cancel(ctx, narration.JobID); err != nil {
		slog.WarnContext(ctx, "Couldn't cancel a forgotten narration.", "item", item, "error", err)
	}

	if err := model.Delete(ctx, &narration); err != nil {
		return err
	}

	return event.Dispatch(ctx, Forgotten{Item: item})
}

// Find returns the item's recording, or nil when it has none, including
// when the service has cleared an old recording out of its cache.
func Find(ctx context.Context, item int64) (*Recording, error) {
	narration, err := model.Query[Narration]().WhereEq("item_id", item).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	job, err := services.From(ctx).TTS.Job(ctx, narration.JobID)
	if errors.Is(err, tts.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return &Recording{Status: Failed, Problem: "The narration service can't be reached right now."}, nil
	}

	r := recording(job)

	return &r, nil
}

func recording(job tts.Job) Recording {
	r := Recording{Status: Generating, Timings: job.Timings}
	if job.AudioURL != nil && job.Playable {
		r.AudioURL = *job.AudioURL
	}

	switch job.Status {
	case "complete":
		r.Status = Ready
	case "queued", "generating":
	default:
		r.Status, r.Problem = Failed, "The recording couldn't be made."
		if job.Error != nil {
			r.Problem = *job.Error
		}
	}

	return r
}
