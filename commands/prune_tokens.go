package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"

	"app/actions"
)

// PruneTokens deletes the storefront sessions of browsers that stopped coming
// back. An expired token already authenticates nobody, so this only keeps the
// table from growing forever.
type PruneTokens struct{}

func (*PruneTokens) Name() string        { return "accounts:prune-tokens" }
func (*PruneTokens) Description() string { return "Delete the expired sessions of the storefront" }

func (*PruneTokens) Flags(*flag.FlagSet) {}

func (*PruneTokens) Run(ctx context.Context, c *console.Console) error {
	deleted, err := actions.PruneTokens(ctx)
	if err != nil {
		return err
	}

	c.Successf("Deleted %d expired sessions.", deleted)

	return nil
}
