package feature_test

import (
	"fmt"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"

	"app/concepts/bookmark"
	"app/database/factories"
	"app/mechanisms/speech"
	"app/services"
	"app/tests"
)

const listPage = `<html><head><title>Packing list</title></head><body><article>
<h1>Packing list</h1>
<p>Everything you need for a week of walking in the hills, and nothing you will end up carrying home unused.</p>
<ul><li><p>A waterproof jacket that actually breathes on the climbs.</p></li><li>Two pairs of wool socks, because one will always be wet.</li></ul>
<p>   </p>
<blockquote><p>Pack light, then take half of it out again.</p></blockquote>
</article></body></html>`

func TestListeningSendsTheArticleParagraphByParagraph(t *testing.T) {
	client := tests.New(t)
	services.From(client.Context()).Speech = &speech.Client{URL: "http://tts.test", PublicURL: "https://tts.tailnet", Token: "secret"}
	fake := httpclienttest.New(client).
		Respond("tts.test/v1/articles/*", httpclienttest.JSON(map[string]any{"id": "abc", "status": "generating", "playable": false})).
		Respond("tts.test/v1/articles", httpclienttest.JSON(map[string]any{"id": "abc", "status": "queued"}).WithStatus(202)).
		Respond("example.com/*", httpclienttest.Text(listPage))
	owner, stranger := client.Create(factories.User), client.Create(factories.User)
	saved, err := bookmark.Save(client.Context(), owner.ID, "https://example.com/packing")
	if err != nil {
		t.Fatal(err)
	}
	listen := fmt.Sprintf("/bookmarks/%d/narration", saved.ID)

	client.Post(listen, nil).AssertRedirect("/login")
	client.ActingAs(&stranger).Post(listen, nil).AssertNotFound()
	client.AssertDatabaseCount("narrations", 0)

	client.ActingAs(&owner).Post(listen, nil).AssertRedirect(fmt.Sprintf("/bookmarks/%d", saved.ID))

	client.AssertDatabaseHas("narrations", db.Values{"item_id": saved.ID, "job_id": "abc"})
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		body, err := req.JSON[struct {
			Segments []speech.Segment `json:"segments"`
		}]()
		if err != nil || req.Method != "POST" {
			return false
		}
		var texts []string
		for _, s := range body.Segments {
			texts = append(texts, s.Text)
		}
		return slices.Equal(texts, []string{
			"Packing list",
			"Everything you need for a week of walking in the hills, and nothing you will end up carrying home unused.",
			"Pack light, then take half of it out again.",
		})
	})
	client.ActingAs(&owner).Get(fmt.Sprintf("/bookmarks/%d", saved.ID)).AssertOK().
		AssertProp("narration.status", "generating")
}

func TestRemovingANarrationStopsItAndForgetsIt(t *testing.T) {
	client := tests.New(t)
	services.From(client.Context()).Speech = &speech.Client{URL: "http://tts.test", PublicURL: "https://tts.tailnet", Token: "secret"}
	fake := httpclienttest.New(client).
		Respond("tts.test/v1/articles/abc/cancel", httpclienttest.Status(503)).
		Respond("tts.test/v1/articles/*", httpclienttest.JSON(map[string]any{"id": "abc", "status": "generating", "playable": false})).
		Respond("tts.test/v1/articles", httpclienttest.JSON(map[string]any{"id": "abc", "status": "queued"}).WithStatus(202)).
		Respond("example.com/*", httpclienttest.Text(listPage))
	owner, stranger := client.Create(factories.User), client.Create(factories.User)
	saved, err := bookmark.Save(client.Context(), owner.ID, "https://example.com/packing")
	if err != nil {
		t.Fatal(err)
	}
	narration := fmt.Sprintf("/bookmarks/%d/narration", saved.ID)
	client.ActingAs(&owner).Post(narration, nil).AssertRedirect(fmt.Sprintf("/bookmarks/%d", saved.ID))

	client.ActingAs(&stranger).Delete(narration).AssertNotFound()
	client.AssertDatabaseHas("narrations", db.Values{"item_id": saved.ID})

	client.ActingAs(&owner).Delete(narration).AssertRedirect(fmt.Sprintf("/bookmarks/%d", saved.ID))

	client.AssertDatabaseMissing("narrations", db.Values{"item_id": saved.ID})
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == "POST" && req.URL == "http://tts.test/v1/articles/abc/cancel" && req.Header.Get("Authorization") == "Bearer secret"
	})
	client.ActingAs(&owner).Get(fmt.Sprintf("/bookmarks/%d", saved.ID)).AssertOK().AssertProp("narration", nil)
}
