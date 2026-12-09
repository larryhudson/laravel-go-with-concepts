package narration_test

import (
	"slices"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/concept/concepttest"
	"app/concepts/narration"
	"app/mechanisms/speech"
	"app/services"
	"app/tests"
)

const job = "4f9c2a1e0b7d4c3a9e8f6b5d2c1a0f9e8d7c6b5a4f3e2d1c0b9a8f7e6d5c4b3a"

func TestPrinciples(t *testing.T) {
	concepttest.Principles(t, narration.Spec, map[string]func(*testing.T){
		"listen": func(t *testing.T) {
			client := withService(t)
			service := httpclienttest.New(client).Respond("tts.test/v1/articles", httpclienttest.JSON(map[string]any{
				"id": job, "status": "generating", "playable": true,
				"audio_url": "/media/" + job + "/sig/index.m3u8", "timings": []any{},
			}).WithStatus(202))

			recording, err := narration.Narrate(client.Context(), 7, "On Gardens", []string{"A garden is a slow argument.", "Plant for the garden you have."})
			if err != nil {
				t.Fatal(err)
			}

			if recording.Status != narration.Generating || recording.AudioURL != "https://tts.tailnet/media/"+job+"/sig/index.m3u8" {
				t.Errorf("recording = %+v, want a playable stream on the tailnet address while it generates", recording)
			}
			service.AssertSent(func(req *httpclienttest.Request) bool {
				body, _ := req.JSON[struct {
					Segments []speech.Segment `json:"segments"`
				}]()
				return req.Header.Get("Authorization") == "Bearer secret" && slices.Equal(body.Segments, []speech.Segment{
					{ID: "title", Text: "On Gardens"},
					{ID: "0", Text: "A garden is a slow argument."},
					{ID: "1", Text: "Plant for the garden you have."},
				})
			})
		},
		"again": func(t *testing.T) {
			client := withService(t)
			complete := httpclienttest.JSON(map[string]any{
				"id": job, "status": "complete", "playable": true,
				"audio_url": "/media/" + job + "/sig/audio.m4a",
				"timings":   []map[string]any{{"id": "title", "start": 0, "end": 1.5}},
			})
			httpclienttest.New(client).
				Respond("tts.test/v1/articles/*", complete).
				Respond("tts.test/v1/articles", complete)

			for range 2 {
				if _, err := narration.Narrate(client.Context(), 7, "On Gardens", []string{"A garden is a slow argument."}); err != nil {
					t.Fatal(err)
				}
			}
			client.AssertDatabaseCount("narrations", 1)

			recording, err := narration.Find(client.Context(), 7)
			if err != nil || recording == nil {
				t.Fatalf("Find = %v, %v", recording, err)
			}
			if recording.Status != narration.Ready || recording.AudioURL != "https://tts.tailnet/media/"+job+"/sig/audio.m4a" || len(recording.Timings) != 1 {
				t.Errorf("recording = %+v, want the finished recording with its timings", recording)
			}
		},
		"failed": func(t *testing.T) {
			client := withService(t)
			service := httpclienttest.New(client).
				Respond("tts.test/v1/articles/*", httpclienttest.JSON(map[string]any{
					"id": job, "status": "failed", "error": "The model ran out of memory.", "playable": false,
				})).
				Respond("tts.test/v1/articles", httpclienttest.JSON(map[string]any{"id": job, "status": "queued"}).WithStatus(202))

			if _, err := narration.Narrate(client.Context(), 7, "On Gardens", []string{"A garden is a slow argument."}); err != nil {
				t.Fatal(err)
			}

			recording, err := narration.Find(client.Context(), 7)
			if err != nil || recording == nil {
				t.Fatalf("Find = %v, %v", recording, err)
			}
			if recording.Status != narration.Failed || recording.Problem != "The model ran out of memory." || recording.AudioURL != "" {
				t.Errorf("recording = %+v, want a failed recording that says why", recording)
			}

			if _, err := narration.Narrate(client.Context(), 7, "On Gardens", []string{"A garden is a slow argument."}); err != nil {
				t.Fatal(err)
			}
			service.AssertSent(func(req *httpclienttest.Request) bool {
				return req.Method == "POST" && req.Data()["retry"] == true
			})
		},
	})
}

// Recordings made before the title had its own segment spoke it as "0" and
// paragraph n as n+1. The service keeps their timings with those IDs, so a
// timing's ID must still come back as its paragraph number.
func TestTimingIDsAreParagraphNumbersForOlderRecordingsToo(t *testing.T) {
	for name, c := range map[string]struct{ stored, want []string }{
		"older":      {stored: []string{"0", "1", "2"}, want: []string{"title", "0", "1"}},
		"newer":      {stored: []string{"title", "0", "1"}, want: []string{"title", "0", "1"}},
		"generating": {stored: []string{}, want: []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			client := withService(t)
			timings := make([]map[string]any, len(c.stored))
			for i, id := range c.stored {
				timings[i] = map[string]any{"id": id, "start": float64(i), "end": float64(i) + 0.9}
			}
			httpclienttest.New(client).Respond("tts.test/v1/articles*", httpclienttest.JSON(map[string]any{
				"id": job, "status": "complete", "playable": true, "audio_url": "/media/" + job + "/sig/audio.m4a", "timings": timings,
			}))
			if _, err := narration.Narrate(client.Context(), 7, "On Gardens", []string{"A garden is a slow argument."}); err != nil {
				t.Fatal(err)
			}

			recording, err := narration.Find(client.Context(), 7)
			if err != nil || recording == nil {
				t.Fatalf("Find = %v, %v", recording, err)
			}
			got := []string{}
			for i, timing := range recording.Timings {
				got = append(got, timing.ID)
				if timing.Start != float64(i) {
					t.Errorf("timing %q starts at %v, want %v", timing.ID, timing.Start, i)
				}
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("timing IDs = %q, want %q", got, c.want)
			}
		})
	}
}

func withService(t *testing.T) *laraveltest.Client {
	client := tests.New(t)
	services.From(client.Context()).Speech = &speech.Client{URL: "http://tts.test", PublicURL: "https://tts.tailnet", Token: "secret"}

	return client
}
