package commands

import (
	"context"
	"time"

	"go.laravel.com/schedule"

	"app/actions"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("payments-sweep", actions.Sweep).EveryMinute().WithoutOverlappingFor(5 * time.Minute)
	s.Command("products:prune-drafts").Daily()
}
