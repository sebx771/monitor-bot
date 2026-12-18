package supabase

import (
	"context"
	"errors"
	"fmt"

	"github.com/sebx771/monitor-bot/internal/logger"
	"github.com/sebx771/monitor-bot/internal/status"
	"github.com/sebx771/monitor-bot/internal/worker"
)

// NewTask builds the worker task for checking Supabase projects across all configured tokens.
func NewTask(tokens []string, store *status.Store) worker.Task {
	return func(ctx context.Context) error {
		log := logger.NewLogger("SUPABASE")
		var services []status.MonitoredService
		var errs []error
		successfulTokens := 0

		for i, token := range tokens {
			checker := NewChecker(NewClient(token), log)

			projects, err := checker.Check()
			if err != nil {
				errs = append(errs, fmt.Errorf("token #%d: %w", i+1, err))
				continue
			}
			successfulTokens++

			for _, p := range projects {
				services = append(services, status.MonitoredService{
					Target: p.Ref,
					State:  p.Status,
				})
			}
		}

		var ws status.WorkerStatus

		switch {
		case len(errs) == 0:
			ws, _ = status.NewWorkerStatus("supabase", "Supabase", status.Operational, services, "")
		case successfulTokens == 0:
			ws, _ = status.NewWorkerStatus("supabase", "Supabase", status.Error, services, "All tokens failed")
		default:
			ws, _ = status.NewWorkerStatus("supabase", "Supabase", status.Degraded, services, "Some tokens failed to check")
		}

		if store != nil {
			store.Set(ws)
		}

		if len(errs) > 0 && successfulTokens == 0 {
			return errors.Join(errs...)
		}

		return nil
	}
}
