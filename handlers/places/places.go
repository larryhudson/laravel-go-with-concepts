package places

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/concepts/bookmark"
	"app/concepts/progress"
	"app/models"
)

type Place struct {
	Paragraph int `json:"paragraph"`
	Within    int `json:"within"`
	Percent   int `json:"percent"`
}

func (f *Place) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Paragraph, rule.Required, rule.Min(0)),
		rule.Field(&f.Within, rule.Required, rule.Between(0, 1000)),
		rule.Field(&f.Percent, rule.Required, rule.Between(0, 100)),
	)
}

// Update is sent by the reader page as you scroll, so it answers with no
// content rather than a page.
func Update(r *web.Request) *web.Response {
	saved, err := owned(r)
	if err != nil {
		return web.Fail(err)
	}

	place, err := r.Validate[Place]()
	if err != nil {
		return web.Fail(err)
	}

	if err := progress.Track(r, saved.ID, place.Paragraph, place.Within, place.Percent); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// Destroy is Mark as unread.
func Destroy(r *web.Request) *web.Response {
	saved, err := owned(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := progress.Forget(r, saved.ID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func owned(r *web.Request) (bookmark.Bookmark, error) {
	return model.Query[bookmark.Bookmark]().WhereEq("user_id", models.CurrentUser(r).ID).FromRoute(r, "bookmark")
}
