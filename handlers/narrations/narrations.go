package narrations

import (
	"log/slog"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/concepts/bookmark"
	"app/concepts/narration"
	"app/concepts/reader"
	"app/models"
)

// Store is the Listen button: it reads the article from Reader view and
// asks Narration to record it.
func Store(r *web.Request) *web.Response {
	saved, err := owned(r)
	if err != nil {
		return web.Fail(err)
	}

	article, err := reader.Find(r, saved.ID)
	if err != nil {
		return web.Fail(err)
	}
	if article == nil || article.Status != reader.Ready {
		return web.Abort(http.StatusConflict)
	}

	paragraphs := append([]string{article.Title}, reader.Paragraphs(article.Content)...)
	if _, err := narration.Narrate(r, saved.ID, article.Title, paragraphs); err != nil {
		slog.WarnContext(r, "Couldn't start a narration.", "bookmark", saved.ID, "error", err)
		r.Session().Flash("status", "Narration couldn't start. Try again in a minute.")
	}

	return web.RedirectRoute("bookmarks.show", "bookmark", &saved)
}

func Destroy(r *web.Request) *web.Response {
	saved, err := owned(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := narration.Forget(r, saved.ID); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("bookmarks.show", "bookmark", &saved)
}

func owned(r *web.Request) (bookmark.Bookmark, error) {
	return model.Query[bookmark.Bookmark]().WhereEq("user_id", models.CurrentUser(r).ID).FromRoute(r, "bookmark")
}
