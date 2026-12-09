package finishes

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/concepts/bookmark"
	"app/concepts/progress"
	"app/models"
)

// Store is Mark as finished, and what the reader page sends when you reach
// the end of an article.
func Store(r *web.Request) *web.Response {
	saved, err := owned(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := progress.Finish(r, saved.ID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func owned(r *web.Request) (bookmark.Bookmark, error) {
	return model.Query[bookmark.Bookmark]().WhereEq("user_id", models.CurrentUser(r).ID).FromRoute(r, "bookmark")
}
