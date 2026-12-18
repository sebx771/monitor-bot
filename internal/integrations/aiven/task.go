package aiven

import (
	"context"
	"errors"
	"fmt"

	"github.com/sebx771/monitor-bot/internal/logger"
	"github.com/sebx771/monitor-bot/internal/status"
	"github.com/sebx771/monitor-bot/internal/worker"
)

// NewTask builds the worker task for checking Aiven services across all configured tokens.
func NewTask(tokens []string, store *status.Store) worker.Task {
	return func(ctx context.Context) error {
		log := logger.NewLogger("AIVEN")
		var allServices []status.MonitoredService
		var errs []error
		successfulChecks := 0

		for i, token := range tokens {
			checker := NewChecker(NewClient(token), log)

			projectServices, err := checker.Check()
			if err != nil {
				errs = append(errs, fmt.Errorf("token #%d: %w", i+1, err))
			}

			if err == nil || len(projectServices) > 0 {
				successfulChecks++
			}

			for _, ps := range projectServices {
				for _, s := range ps.Services {
					allServices = append(allServices, status.MonitoredService{
						Target: s.Name,
						Scope:  ps.Project,
						State:  s.State,
					})
				}
			}
		}

		var ws status.WorkerStatus

		switch {
		case len(errs) == 0:
			ws, _ = status.NewWorkerStatus("aiven", "Aiven", status.Operational, allServices, "")
		case successfulChecks == 0:
			ws, _ = status.NewWorkerStatus("aiven", "Aiven", status.Error, allServices, "All projects failed")
		default:
			ws, _ = status.NewWorkerStatus("aiven", "Aiven", status.Degraded, allServices, "Some projects failed to check")
		}

		if store != nil {
			store.Set(ws)
		}

		if len(errs) > 0 && successfulChecks == 0 {
			return errors.Join(errs...)
		}

		return nil
	}
}
