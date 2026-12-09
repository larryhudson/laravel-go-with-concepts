package speech_test

import (
	"context"
	"testing"

	"go.laravel.com/httpclienttest"

	"app/concept/concepttest"
	"app/mechanisms/speech"
	"app/tests"
)

func TestPrinciples(t *testing.T) {
	service := &speech.Client{URL: "http://tts.test", PublicURL: "https://tts.tailnet", Token: "secret"}

	concepttest.Principles(t, speech.Spec, map[string]func(*testing.T){
		"stream": func(t *testing.T) {
			client := tests.New(t)
			httpclienttest.New(client).Respond("tts.test/v1/articles", httpclienttest.JSON(map[string]any{
				"id": "job-1", "status": "generating", "playable": true,
				"audio_url": "/media/job-1/sig/index.m3u8",
			}).WithStatus(202))

			job, err := service.Generate(client.Context(), "read-later:7", "On Gardens", []speech.Segment{{ID: "title", Text: "On Gardens"}})
			if err != nil {
				t.Fatal(err)
			}

			if !job.Playable || job.Status != "generating" || job.AudioURL == nil || *job.AudioURL != "https://tts.tailnet/media/job-1/sig/index.m3u8" {
				t.Errorf("job = %+v, want audio playable from the public address while it's generating", job)
			}
		},
		"cancel": func(t *testing.T) {
			client := tests.New(t)
			httpclienttest.New(client).Respond("tts.test/v1/articles/*/cancel", httpclienttest.JSON(map[string]any{"detail": "Article not found."}).WithStatus(404))

			if err := service.Cancel(client.Context(), "job-gone"); err != nil {
				t.Errorf("Cancel of a missing recording = %v, want nil", err)
			}
		},
	})
}

func TestGenerateNeedsTheServiceConfigured(t *testing.T) {
	if _, err := (&speech.Client{}).Generate(context.Background(), "x", "t", nil); err == nil {
		t.Error("Generate without TTS_URL and TTS_TOKEN succeeded, want an error")
	}
}
