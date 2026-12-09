package syncs_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"

	"app/concept/concepttest"
	"app/concepts/bookmark"
	"app/concepts/progress"
	"app/database/factories"
	"app/syncs"
	"app/tests"
)

func TestTheAppIsComposedOfWellFormedConcepts(t *testing.T) {
	concepttest.Composed(t, syncs.App)
}

func TestConceptsStayFreestanding(t *testing.T) {
	concepttest.Independent(t, syncs.App)
}

func TestSavingALinkFetchesItsArticle(t *testing.T) {
	client := tests.New(t)
	pages := httpclienttest.New(client).Respond("example.com/*", httpclienttest.Text("<html><body><p>Hello</p></body></html>"))
	user := client.Create(factories.User)

	saved, err := bookmark.Save(client.Context(), user.ID, "https://example.com/hello")
	if err != nil {
		t.Fatal(err)
	}

	pages.AssertSentCount(1)
	client.AssertDatabaseHas("reader_articles", db.Values{"item_id": saved.ID, "url": "https://example.com/hello"})
}

func TestRemovingABookmarkForgetsItsArticleAndPlace(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client)
	user := client.Create(factories.User)

	saved, err := bookmark.Save(client.Context(), user.ID, "https://example.com/hello")
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("reader_articles", db.Values{"item_id": saved.ID})
	if err := progress.Track(client.Context(), saved.ID, 2, 0, 40); err != nil {
		t.Fatal(err)
	}

	if err := bookmark.Remove(client.Context(), user.ID, saved.ID); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseMissing("reader_articles", db.Values{"item_id": saved.ID})
	client.AssertDatabaseMissing("reading_progress", db.Values{"item_id": saved.ID})
}
