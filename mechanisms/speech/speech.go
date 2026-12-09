// Package speech is the Speech mechanism: a client for a text-to-speech
// service that turns ordered text into audio. TTS_URL, TTS_PUBLIC_URL and
// TTS_TOKEN configure it.
package speech

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"go.laravel.com/httpclient"

	"app/concept"
)

//go:embed JOURNAL.md
var journal string

// Spec describes Speech for developers. Its users are concepts, such as
// Narration, never people.
var Spec = concept.Spec{
	Name:    "Speech",
	Types:   []string{"Segment"},
	Purpose: "Turn ordered text into audio that can play while it's still being made, with when each part is spoken.",
	State: `recording: ID -> Recording        -- held by the service
segments: Recording -> seq Segment
timing: Recording -> Segment -> Seconds`,
	Actions: []concept.Action{
		{Func: (*Client).Generate, Summary: "Starts recording a list of segments, or returns the recording the service already has for the same text."},
		{Func: (*Client).Job, Summary: "Reports how far a recording has got, where its audio is, and when each segment starts."},
		{Func: (*Client).Cancel, Summary: "Stops making a recording, keeping what's already finished."},
	},
	Principles: []concept.Principle{
		{ID: "stream", Says: "After segments are sent, their audio can be played from a public address before the whole recording is finished."},
		{ID: "cancel", Says: "Cancelling a recording that doesn't exist, or has already finished, is not an error, so callers can always clean up."},
	},
	Journal: journal,
}

type Client struct {
	// URL is where this app reaches the service, PublicURL is where
	// listeners' browsers reach it for audio.
	URL       string
	PublicURL string
	Token     string
}

type Segment struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type Timing struct {
	ID    string  `json:"id"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

type Job struct {
	ID       string   `json:"id"`
	Status   string   `json:"status"`
	Error    *string  `json:"error"`
	Playable bool     `json:"playable"`
	AudioURL *string  `json:"audio_url"`
	Timings  []Timing `json:"timings"`
}

var ErrNotFound = errors.New("tts: recording not found")

// Generate starts a recording, or returns the one the service already has
// for the same text and voice. Retry resumes a failed attempt, which is
// always what a user pressing Listen wants...
func (c *Client) Generate(ctx context.Context, articleID, title string, segments []Segment) (Job, error) {
	if c.URL == "" || c.Token == "" {
		return Job{}, errors.New("tts: TTS_URL and TTS_TOKEN must be set")
	}

	res, err := httpclient.Token(c.Token).
		JSON(map[string]any{"article_id": articleID, "title": title, "segments": segments, "retry": true}).
		Post(ctx, c.URL+"/v1/articles")
	if err != nil {
		return Job{}, fmt.Errorf("tts: %w", err)
	}
	if res.Failed() {
		return Job{}, fmt.Errorf("tts: the service answered %d: %s", res.Status, res.Text())
	}

	return c.decode(res)
}

func (c *Client) Job(ctx context.Context, id string) (Job, error) {
	res, err := httpclient.Token(c.Token).Get(ctx, c.URL+"/v1/articles/"+url.PathEscape(id))
	if err != nil {
		return Job{}, fmt.Errorf("tts: %w", err)
	}
	if res.Status == http.StatusNotFound {
		return Job{}, ErrNotFound
	}
	if res.Failed() {
		return Job{}, fmt.Errorf("tts: the service answered %d", res.Status)
	}

	return c.decode(res)
}

// Cancel stops generating a recording, if it is still being made. The
// service keeps the chunks it has finished.
func (c *Client) Cancel(ctx context.Context, id string) error {
	res, err := httpclient.Token(c.Token).Post(ctx, c.URL+"/v1/articles/"+url.PathEscape(id)+"/cancel")
	if err != nil {
		return fmt.Errorf("tts: %w", err)
	}
	if res.Failed() && res.Status != http.StatusNotFound {
		return fmt.Errorf("tts: the service answered %d", res.Status)
	}

	return nil
}

// decode resolves the job's relative audio URL against the public address,
// as the service requires...
func (c *Client) decode(res *httpclient.Response) (Job, error) {
	job, err := res.JSON[Job]()
	if err != nil {
		return Job{}, fmt.Errorf("tts: %w", err)
	}
	if job.AudioURL != nil {
		resolved := c.PublicURL + *job.AudioURL
		job.AudioURL = &resolved
	}

	return job, nil
}
