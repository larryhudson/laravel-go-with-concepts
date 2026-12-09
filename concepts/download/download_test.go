package download_test

import (
	"fmt"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/concept/concepttest"
	"app/concepts/bookmark"
	"app/concepts/download"
	"app/concepts/narration"
	"app/database/factories"
	"app/mechanisms/speech"
	"app/models"
	"app/services"
	"app/tests"
)

// Download's actions run in the service worker, so these scenarios check the
// server's half of each principle: what /downloads tells a device to keep.
func TestPrinciples(t *testing.T) {
	concepttest.Principles(t, download.Spec, map[string]func(*testing.T){
		"offline": func(t *testing.T) {
			client, owner := setUp(t)
			stranger := client.Create(factories.User)
			finished, generating, plain := save(t, client, owner, "a"), save(t, client, owner, "b"), save(t, client, owner, "c")
			save(t, client, stranger, "theirs")
			for _, b := range []bookmark.Bookmark{finished, generating} {
				if _, err := narration.Narrate(client.Context(), b.ID, "Title", []string{"Text"}); err != nil {
					t.Fatal(err)
				}
			}

			client.GetJSON("/downloads").AssertUnauthorized()
			client.ActingAs(&owner).GetJSON("/downloads").AssertOK().AssertExactJSON(map[string]any{
				"downloads": []map[string]any{
					{"id": plain.ID, "page": page(plain)},
					{"id": generating.ID, "page": page(generating)},
					{"id": finished.ID, "page": page(finished), "audio": "https://tts.tailnet/media/done/sig/audio.m4a"},
				},
			})
		},
		"current": func(t *testing.T) {
			client, owner := setUp(t)
			kept, removed := save(t, client, owner, "kept"), save(t, client, owner, "removed")
			client.ActingAs(&owner).GetJSON("/downloads").AssertOK().AssertJSONCount("downloads", 2)

			if err := bookmark.Remove(client.Context(), owner.ID, removed.ID); err != nil {
				t.Fatal(err)
			}
			added := save(t, client, owner, "added")

			client.ActingAs(&owner).GetJSON("/downloads").AssertOK().AssertExactJSON(map[string]any{
				"downloads": []map[string]any{
					{"id": added.ID, "page": page(added)},
					{"id": kept.ID, "page": page(kept)},
				},
			})
		},
	})
}

func setUp(t *testing.T) (*laraveltest.Client, models.User) {
	client := tests.New(t)
	services.From(client.Context()).Speech = &speech.Client{URL: "http://tts.test", PublicURL: "https://tts.tailnet", Token: "secret"}
	httpclienttest.New(client).
		Respond("tts.test/v1/articles/done", httpclienttest.JSON(map[string]any{
			"id": "done", "status": "complete", "playable": true, "audio_url": "/media/done/sig/audio.m4a",
		})).
		Respond("tts.test/v1/articles/busy", httpclienttest.JSON(map[string]any{
			"id": "busy", "status": "generating", "playable": true, "audio_url": "/media/busy/sig/index.m3u8",
		})).
		Respond("tts.test/v1/articles", httpclienttest.NewSequence(
			httpclienttest.JSON(map[string]any{"id": "done", "status": "complete"}),
			httpclienttest.JSON(map[string]any{"id": "busy", "status": "generating"}),
		))

	return client, client.Create(factories.User)
}

func save(t *testing.T, client *laraveltest.Client, user models.User, slug string) bookmark.Bookmark {
	t.Helper()

	saved, err := bookmark.Save(client.Context(), user.ID, "https://example.com/"+slug)
	if err != nil {
		t.Fatal(err)
	}

	return saved
}

func page(b bookmark.Bookmark) string {
	return fmt.Sprintf("/bookmarks/%d", b.ID)
}
