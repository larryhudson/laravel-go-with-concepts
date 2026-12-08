package narration_test

import (
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/concept/concepttest"
	"app/concepts/narration"
	"app/services"
	"app/tests"
	"app/tts"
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

			recording, err := narration.Narrate(client.Context(), 7, "On Gardens", []string{"On Gardens", "A garden is a slow argument."})
			if err != nil {
				t.Fatal(err)
			}

			if recording.Status != narration.Generating || recording.AudioURL != "https://tts.tailnet/media/"+job+"/sig/index.m3u8" {
				t.Errorf("recording = %+v, want a playable stream on the tailnet address while it generates", recording)
			}
			service.AssertSent(func(req *httpclienttest.Request) bool {
				body, _ := req.JSON[struct {
					Segments []tts.Segment `json:"segments"`
				}]()
				return req.Header.Get("Authorization") == "Bearer secret" && len(body.Segments) == 2 &&
					body.Segments[1] == tts.Segment{ID: "1", Text: "A garden is a slow argument."}
			})
		},
		"again": func(t *testing.T) {
			client := withService(t)
			complete := httpclienttest.JSON(map[string]any{
				"id": job, "status": "complete", "playable": true,
				"audio_url": "/media/" + job + "/sig/audio.m4a",
				"timings":   []map[string]any{{"id": "0", "start": 0, "end": 1.5}},
			})
			httpclienttest.New(client).
				Respond("tts.test/v1/articles/*", complete).
				Respond("tts.test/v1/articles", complete)

			for range 2 {
				if _, err := narration.Narrate(client.Context(), 7, "On Gardens", []string{"On Gardens"}); err != nil {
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

			if _, err := narration.Narrate(client.Context(), 7, "On Gardens", []string{"On Gardens"}); err != nil {
				t.Fatal(err)
			}

			recording, err := narration.Find(client.Context(), 7)
			if err != nil || recording == nil {
				t.Fatalf("Find = %v, %v", recording, err)
			}
			if recording.Status != narration.Failed || recording.Problem != "The model ran out of memory." || recording.AudioURL != "" {
				t.Errorf("recording = %+v, want a failed recording that says why", recording)
			}

			if _, err := narration.Narrate(client.Context(), 7, "On Gardens", []string{"On Gardens"}); err != nil {
				t.Fatal(err)
			}
			service.AssertSent(func(req *httpclienttest.Request) bool {
				return req.Method == "POST" && req.Data()["retry"] == true
			})
		},
	})
}

func withService(t *testing.T) *laraveltest.Client {
	client := tests.New(t)
	services.From(client.Context()).TTS = &tts.Client{URL: "http://tts.test", PublicURL: "https://tts.tailnet", Token: "secret"}

	return client
}
