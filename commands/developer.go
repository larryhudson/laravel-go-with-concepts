package commands

import (
	"context"
	"flag"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Developer lets a user open the developer guide, or stops them.
type Developer struct {
	revoke bool
}

func (*Developer) Name() string        { return "users:developer" }
func (*Developer) Description() string { return "Let a user open the developer guide" }

func (d *Developer) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&d.revoke, "revoke", false, "Stop the user opening the developer guide")
}

func (*Developer) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "EMAIL", Description: "The user's email address", Required: true}}
}

func (d *Developer) Run(ctx context.Context, c *console.Console) error {
	updated, err := model.Query[models.User]().WhereEq("email", c.Args[0]).Update(ctx, db.Values{"developer": !d.revoke})
	if err != nil {
		return err
	}
	if updated == 0 {
		c.Errorf("No user has the email %s.", c.Args[0])

		return nil
	}

	if d.revoke {
		c.Successf("%s can no longer open the developer guide.", c.Args[0])
	} else {
		c.Successf("%s can now open the developer guide at /guide/internals.", c.Args[0])
	}

	return nil
}
