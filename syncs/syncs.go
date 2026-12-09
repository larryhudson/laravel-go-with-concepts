// Package syncs composes the concepts into the read-later app. It is the
// only package that knows about more than one concept.
package syncs

import (
	"context"

	"app/concept"
	"app/concepts/bookmark"
	"app/concepts/download"
	"app/concepts/narration"
	"app/concepts/progress"
	"app/concepts/reader"
	"app/mechanisms/speech"
)

var App = concept.App{
	Name:       "Read later",
	Include:    []concept.Spec{bookmark.Spec, reader.Spec, progress.Spec, narration.Spec, download.Spec},
	Mechanisms: []concept.Spec{speech.Spec},
	Syncs: []concept.Sync{
		concept.OnQueued(bookmark.Save,
			"When you save a link, the app fetches the article so you can read it here.",
			queueFetch, reader.Extract),
		concept.On(bookmark.Remove,
			"Removing a bookmark also throws away its article text, narration and your place in it.",
			forgetRemoved, reader.Forget, narration.Forget, progress.Forget),
	},
}

type FetchSavedPage struct {
	Bookmark int64
	URL      string
}

func queueFetch(e bookmark.Saved) FetchSavedPage {
	return FetchSavedPage{Bookmark: e.Bookmark, URL: e.URL}
}

func (j FetchSavedPage) Handle(ctx context.Context) error {
	return reader.Extract(ctx, j.Bookmark, j.URL)
}

func forgetRemoved(ctx context.Context, e bookmark.Removed) error {
	if err := reader.Forget(ctx, e.Bookmark); err != nil {
		return err
	}

	if err := narration.Forget(ctx, e.Bookmark); err != nil {
		return err
	}

	return progress.Forget(ctx, e.Bookmark)
}
