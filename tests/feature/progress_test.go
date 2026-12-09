package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"

	"app/concepts/bookmark"
	"app/database/factories"
	"app/tests"
)

func TestReadingSavesYourPlaceOnlyInYourOwnBookmarks(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client)
	owner, stranger := client.Create(factories.User), client.Create(factories.User)
	saved, err := bookmark.Save(client.Context(), owner.ID, "https://example.com/essay")
	if err != nil {
		t.Fatal(err)
	}
	place := fmt.Sprintf("/bookmarks/%d/place", saved.ID)

	client.ActingAs(&stranger).PutJSON(place, map[string]any{"paragraph": 4, "within": 600, "percent": 30}).AssertNotFound()
	client.ActingAs(&owner).PutJSON(place, map[string]any{"paragraph": -1, "within": 1001, "percent": 130}).AssertInvalid("paragraph", "within", "percent")
	client.AssertDatabaseCount("reading_progress", 0)

	client.ActingAs(&owner).PutJSON(place, map[string]any{"paragraph": 4, "within": 600, "percent": 30}).AssertNoContent()

	client.AssertDatabaseHas("reading_progress", db.Values{"item_id": saved.ID, "paragraph": 4, "within": 600, "percent": 30})
}

func TestMarkingFinishedAndUnread(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client)
	owner, stranger := client.Create(factories.User), client.Create(factories.User)
	saved, err := bookmark.Save(client.Context(), owner.ID, "https://example.com/essay")
	if err != nil {
		t.Fatal(err)
	}
	finish, place := fmt.Sprintf("/bookmarks/%d/finish", saved.ID), fmt.Sprintf("/bookmarks/%d/place", saved.ID)

	client.ActingAs(&stranger).From("/").Post(finish, nil).AssertNotFound()
	client.AssertDatabaseCount("reading_progress", 0)

	client.ActingAs(&owner).From("/").Post(finish, nil).AssertRedirect("/")
	client.AssertDatabaseCount("reading_progress", 1)
	client.AssertDatabaseMissing("reading_progress", db.Values{"item_id": saved.ID, "finished_at": nil})

	client.ActingAs(&stranger).From("/").Delete(place).AssertNotFound()
	client.ActingAs(&owner).From("/").Delete(place).AssertRedirect("/")
	client.AssertDatabaseCount("reading_progress", 0)
}
