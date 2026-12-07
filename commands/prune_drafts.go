package commands

import (
	"context"
	"flag"
	"time"

	"go.laravel.com/console"

	"app/actions"
)

// PruneDrafts deletes the products nobody finished loading from their phone.
type PruneDrafts struct {
	hours int
}

func (*PruneDrafts) Name() string        { return "products:prune-drafts" }
func (*PruneDrafts) Description() string { return "Delete the product drafts nobody finished" }

func (p *PruneDrafts) Flags(flags *flag.FlagSet) {
	flags.IntVar(&p.hours, "hours", 72, "Delete drafts last touched more than this many `hours` ago")
}

func (p *PruneDrafts) Run(ctx context.Context, c *console.Console) error {
	deleted, err := actions.PruneDrafts(ctx, time.Duration(p.hours)*time.Hour)
	if err != nil {
		return err
	}

	c.Successf("Deleted %d drafts.", deleted)

	return nil
}
