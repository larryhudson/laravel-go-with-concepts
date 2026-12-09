package bookmarks

import (
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/concepts/bookmark"
	"app/concepts/narration"
	"app/concepts/progress"
	"app/concepts/reader"
	"app/models"
)

type NewBookmark struct {
	URL string `json:"url"`
}

func (f *NewBookmark) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.URL, rule.Required, rule.URL, rule.Max(2048)),
	)
}

// Item is a bookmark as the list and the reader show it, with whatever
// Reader view knows about its page and how far through it you are.
type Item struct {
	ID       int64              `json:"id"`
	URL      string             `json:"url"`
	SavedAt  time.Time          `json:"savedAt"`
	Article  *reader.Article    `json:"article"`
	Fetching bool               `json:"fetching"`
	Progress *progress.Progress `json:"progress"`
}

// IndexPage is your list.
type IndexPage struct {
	Bookmarks []Item `json:"bookmarks"`
}

func (IndexPage) Component() string { return "Bookmarks/Index" }

// ShowPage is one bookmark in the reader, with its narration if it has one.
type ShowPage struct {
	Bookmark  Item                 `json:"bookmark"`
	Narration *narration.Recording `json:"narration"`
}

func (ShowPage) Component() string { return "Bookmarks/Show" }

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	saved, err := bookmark.List(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	ids := make([]int64, len(saved))
	for i, b := range saved {
		ids[i] = b.ID
	}
	articles, err := reader.ForItems(r, ids)
	if err != nil {
		return web.Fail(err)
	}

	places, err := progress.ForItems(r, ids)
	if err != nil {
		return web.Fail(err)
	}

	items := make([]Item, len(saved))
	for i, b := range saved {
		item := Item{ID: b.ID, URL: b.URL, SavedAt: b.CreatedAt, Fetching: true}
		if article, ok := articles[b.ID]; ok {
			article.Content = ""
			item.Article, item.Fetching = &article, false
		}
		if place, ok := places[b.ID]; ok {
			item.Progress = &place
		}
		items[i] = item
	}

	return inertia.RenderPage(IndexPage{Bookmarks: items})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewBookmark]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := bookmark.Save(r, models.CurrentUser(r).ID, form.URL); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}

func Show(r *web.Request) *web.Response {
	saved, err := owned(r)
	if err != nil {
		return web.Fail(err)
	}

	article, err := reader.Find(r, saved.ID)
	if err != nil {
		return web.Fail(err)
	}

	recording, err := narration.Find(r, saved.ID)
	if err != nil {
		return web.Fail(err)
	}

	place, err := progress.Find(r, saved.ID)
	if err != nil {
		return web.Fail(err)
	}

	item := Item{ID: saved.ID, URL: saved.URL, SavedAt: saved.CreatedAt, Article: article, Fetching: article == nil, Progress: place}

	return inertia.RenderPage(ShowPage{Bookmark: item, Narration: recording})
}

func Destroy(r *web.Request) *web.Response {
	saved, err := owned(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := bookmark.Remove(r, saved.UserID, saved.ID); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}

func owned(r *web.Request) (bookmark.Bookmark, error) {
	return model.Query[bookmark.Bookmark]().WhereEq("user_id", models.CurrentUser(r).ID).FromRoute(r, "bookmark")
}
