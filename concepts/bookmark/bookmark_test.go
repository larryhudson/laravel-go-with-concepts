package bookmark_test

import (
	"slices"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/concept/concepttest"
	"app/concepts/bookmark"
	"app/database/factories"
	"app/tests"
)

func TestPrinciples(t *testing.T) {
	concepttest.Principles(t, bookmark.Spec, map[string]func(*testing.T){
		"keep": func(t *testing.T) {
			client := tests.New(t)
			httpclienttest.New(client)
			ctx := client.Context()
			me, someoneElse := client.Create(factories.User), client.Create(factories.User)

			saved, err := bookmark.Save(ctx, me.ID, "https://example.com/essay")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := bookmark.Save(ctx, someoneElse.ID, "https://example.com/other"); err != nil {
				t.Fatal(err)
			}

			assertList(t, client, me.ID, saved.ID)

			if err := bookmark.Remove(ctx, someoneElse.ID, saved.ID); err == nil {
				t.Error("someone else removed my bookmark")
			}
			assertList(t, client, me.ID, saved.ID)

			if err := bookmark.Remove(ctx, me.ID, saved.ID); err != nil {
				t.Fatal(err)
			}
			assertList(t, client, me.ID)
		},
	})
}

func assertList(t *testing.T, client *laraveltest.Client, user int64, want ...int64) {
	t.Helper()

	list, err := bookmark.List(client.Context(), user)
	if err != nil {
		t.Fatal(err)
	}

	var got []int64
	for _, b := range list {
		got = append(got, b.ID)
	}
	if !slices.Equal(got, want) {
		t.Errorf("list = %v, want %v", got, want)
	}
}
