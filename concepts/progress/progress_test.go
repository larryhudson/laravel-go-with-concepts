package progress_test

import (
	"fmt"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/concept/concepttest"
	"app/concepts/bookmark"
	"app/concepts/progress"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPrinciples(t *testing.T) {
	concepttest.Principles(t, progress.Spec, map[string]func(*testing.T){
		"resume": func(t *testing.T) {
			client, owner, saved := setUp(t)
			page := fmt.Sprintf("/bookmarks/%d", saved.ID)
			client.ActingAs(&owner).Get(page).AssertOK().AssertProp("bookmark.progress", nil)

			if err := progress.Track(client.Context(), saved.ID, 3, 500, 20); err != nil {
				t.Fatal(err)
			}
			if err := progress.Track(client.Context(), saved.ID, 7, 250, 45); err != nil {
				t.Fatal(err)
			}

			client.ActingAs(&owner).Get(page).AssertOK().
				AssertProp("bookmark.progress.paragraph", 7).
				AssertProp("bookmark.progress.within", 250).
				AssertProp("bookmark.progress.percent", 45).
				AssertProp("bookmark.progress.finishedAt", nil)
		},
		"finish": func(t *testing.T) {
			client, owner, saved := setUp(t)
			page := fmt.Sprintf("/bookmarks/%d", saved.ID)
			if err := progress.Track(client.Context(), saved.ID, 12, 1000, 100); err != nil {
				t.Fatal(err)
			}

			if err := progress.Finish(client.Context(), saved.ID); err != nil {
				t.Fatal(err)
			}
			if err := progress.Track(client.Context(), saved.ID, 9, 0, 80); err != nil {
				t.Fatal(err)
			}

			client.ActingAs(&owner).Get("/").AssertOK().
				AssertProp("bookmarks.0.id", saved.ID).
				AssertProp("bookmarks.0.progress.paragraph", 9)
			place, err := progress.Find(client.Context(), saved.ID)
			if err != nil {
				t.Fatal(err)
			}
			if place == nil || place.FinishedAt == nil {
				t.Fatalf("progress = %+v, want it finished even after scrolling back", place)
			}

			if err := progress.Forget(client.Context(), saved.ID); err != nil {
				t.Fatal(err)
			}

			client.ActingAs(&owner).Get(page).AssertOK().AssertProp("bookmark.progress", nil)
		},
	})
}

func setUp(t *testing.T) (*laraveltest.Client, models.User, bookmark.Bookmark) {
	client := tests.New(t)
	httpclienttest.New(client)
	owner := client.Create(factories.User)

	saved, err := bookmark.Save(client.Context(), owner.ID, "https://example.com/essay")
	if err != nil {
		t.Fatal(err)
	}

	return client, owner, saved
}
