package commands

import (
	"context"
	"time"

	"go.laravel.com/schedule"

	"app/actions"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("payments-sweep", actions.Sweep).EveryMinute().WithoutOverlappingFor(5 * time.Minute)
	s.Call("bank-reconciliation", actions.ReconcileBank).Hourly().WithoutOverlappingFor(10 * time.Minute)
	s.Call("agreements-expire", actions.ExpireAgreements).EveryFiveMinutes().WithoutOverlappingFor(5 * time.Minute)
	s.Call("salon-appointments-expire", actions.ExpireSalonDeposits).EveryFiveMinutes().WithoutOverlappingFor(5 * time.Minute)
	s.Command("products:prune-drafts").Daily()
	s.Command("accounts:prune-tokens").Daily()
	s.Command("db:backup").DailyAt("02:00")
}
