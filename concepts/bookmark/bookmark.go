package bookmark

import (
	"context"
	_ "embed"
	"time"

	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/concept"
)

//go:embed JOURNAL.md
var journal string

var Spec = concept.Spec{
	Name:    "Bookmark",
	Types:   []string{"User"},
	Purpose: "Keep links you want to come back to.",
	State: `saved: User -> set Bookmark
url: Bookmark -> URL`,
	Actions: []concept.Action{
		{Func: Save, Summary: "Adds a link to your list."},
		{Func: Remove, Summary: "Takes a link off your list for good."},
	},
	Principles: []concept.Principle{
		{ID: "keep", Says: "After you save a link, it stays in your list until you remove it."},
	},
	Journal: journal,
}

type Bookmark struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Example is the bookmark the guide uses to show what a saved link looks
// like. Other concepts' examples describe the same item, by its ID.
var Example = Bookmark{ID: 1, URL: "https://example.com/the-art-of-slow-reading"}

type Saved struct {
	Bookmark int64
	URL      string
}

type Removed struct {
	Bookmark int64
}

func Save(ctx context.Context, user int64, url string) (Bookmark, error) {
	bookmark := Bookmark{UserID: user, URL: url}
	if err := model.Create(ctx, &bookmark); err != nil {
		return Bookmark{}, err
	}

	return bookmark, event.Dispatch(ctx, Saved{Bookmark: bookmark.ID, URL: url})
}

func Remove(ctx context.Context, user, id int64) error {
	bookmark, err := Find(ctx, user, id)
	if err != nil {
		return err
	}

	if err := model.Delete(ctx, &bookmark); err != nil {
		return err
	}

	return event.Dispatch(ctx, Removed{Bookmark: id})
}

// Find returns one of the user's bookmarks, or a not-found error for
// anyone else's.
func Find(ctx context.Context, user, id int64) (Bookmark, error) {
	return model.Query[Bookmark]().WhereEq("user_id", user).Find(ctx, id)
}

func List(ctx context.Context, user int64) ([]Bookmark, error) {
	return model.Query[Bookmark]().WhereEq("user_id", user).Latest("created_at").OrderByDesc("id").Get(ctx)
}
