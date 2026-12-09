package progress

import (
	"context"
	_ "embed"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/concept"
)

//go:embed JOURNAL.md
var journal string

var Spec = concept.Spec{
	Name:    "Reading progress",
	Types:   []string{"Item"},
	Purpose: "Pick up each article where you left off, and see how far through it you are.",
	State: `place: Item -> Paragraph x Fraction
percent: Item -> 0..100
finished: set Item`,
	Actions: []concept.Action{
		{Func: Track, Summary: "Remembers where you are in an article as you scroll through it."},
		{Func: Finish, Summary: "Marks an article as finished, either when you reach its end or when you say so."},
		{Func: Forget, Summary: "Forgets your place in an article, so it's unread again."},
	},
	Principles: []concept.Principle{
		{ID: "resume", Says: "After you read part of an article, opening it again, on this device or another, takes you back to where you stopped."},
		{ID: "finish", Says: "When you reach the end of an article, it's marked finished and stays in your list, until you mark it unread to start again from the top."},
	},
	Journal: journal,
}

// Progress is how far through an item the reader is. Paragraph counts the
// article's paragraphs from zero, as Reader view numbers them, and Within is
// how far into that paragraph, in thousandths, so a place carries over
// between screens of different widths; Percent is only for showing.
type Progress struct {
	ID         int64      `json:"-"`
	ItemID     int64      `json:"-"`
	Paragraph  int        `json:"paragraph"`
	Within     int        `json:"within"`
	Percent    int        `json:"percent"`
	FinishedAt *time.Time `json:"finishedAt"`
	CreatedAt  time.Time  `json:"-"`
	UpdatedAt  time.Time  `json:"updatedAt"`
}

func (Progress) TableName() string { return "reading_progress" }

// Example is how far through the example bookmark the guide says you are.
var Example = Progress{ItemID: 1, Paragraph: 12, Within: 400, Percent: 40}

type Tracked struct {
	Item      int64
	Paragraph int
}

type Finished struct {
	Item int64
}

type Forgotten struct {
	Item int64
}

func Track(ctx context.Context, item int64, paragraph, within, percent int) error {
	place := db.Values{"paragraph": paragraph, "within": within, "percent": percent}
	if _, _, err := model.UpdateOrCreate[Progress](ctx, db.Values{"item_id": item}, place); err != nil {
		return err
	}

	return event.Dispatch(ctx, Tracked{Item: item, Paragraph: paragraph})
}

func Finish(ctx context.Context, item int64) error {
	if _, _, err := model.UpdateOrCreate[Progress](ctx, db.Values{"item_id": item}, db.Values{"finished_at": date.Now(ctx)}); err != nil {
		return err
	}

	return event.Dispatch(ctx, Finished{Item: item})
}

func Forget(ctx context.Context, item int64) error {
	if _, err := model.Query[Progress]().WhereEq("item_id", item).Delete(ctx); err != nil {
		return err
	}

	return event.Dispatch(ctx, Forgotten{Item: item})
}

// Find returns how far through the item the reader is, or nil if it's unread.
func Find(ctx context.Context, item int64) (*Progress, error) {
	progress, err := model.Query[Progress]().WhereEq("item_id", item).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &progress, nil
}

// ForItems returns the progress for the items that aren't unread, keyed by item.
func ForItems(ctx context.Context, items []int64) (map[int64]Progress, error) {
	rows, err := model.Query[Progress]().WhereIn("item_id", items).Get(ctx)
	if err != nil {
		return nil, err
	}

	byItem := make(map[int64]Progress, len(rows))
	for _, p := range rows {
		byItem[p.ItemID] = p
	}

	return byItem, nil
}
