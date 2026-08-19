package application

import (
	"context"
	"fmt"
	"github.com/example/verifiable-audit-ledger/internal/domain"
	"github.com/example/verifiable-audit-ledger/internal/platform"
)

func (s *Service) CreateExport(ctx context.Context, space, ledger string, start, end int64) (domain.ExportJob, error) {
	l, e := s.store.GetLedger(ctx, space, ledger)
	if e != nil {
		return domain.ExportJob{}, e
	}
	if start < 1 || end < start || end >= l.NextSequence {
		return domain.ExportJob{}, fmt.Errorf("%w: export range", domain.ErrInvalid)
	}
	now := s.clock.Now()
	job := domain.ExportJob{ID: platform.NewID("exp"), LedgerID: ledger, StartSequence: start, EndSequence: end, Status: "queued", CreatedAt: now, UpdatedAt: now}
	return s.store.CreateExport(ctx, space, job)
}
func (s *Service) GetExport(ctx context.Context, space, ledger, id string) (domain.ExportJob, error) {
	job, err := s.store.GetExport(ctx, space, ledger, id)
	if err != nil {
		return domain.ExportJob{}, err
	}
	return NormalizeExportState(job), nil
}

// NormalizeExportState reconciles an export job's status after a service
// restart reclaims it. A finished job keeps its terminal status (a succeeded
// retry must not be reported as running again); a retrying job keeps waiting
// for the next reclaim attempt. Only a stale "running" entry — whose worker
// vanished when the process restarted — is rolled back to retrying so it can
// be reclaimed.
func NormalizeExportState(job domain.ExportJob) domain.ExportJob {
	if job.Status == domain.ExportRunning {
		job.Status = domain.ExportRetrying
	}
	return job
}

func TransitionExportState(job domain.ExportJob, next string) (domain.ExportJob, error) {
	if !job.CanTransitionTo(next) {
		return job, fmt.Errorf("%w: export transition %s to %s", domain.ErrConflict, job.Status, next)
	}
	job.Status = next
	return job, nil
}

// ExportVisibleInQueue reports whether the job should be counted in the queue
// statistics. Reclaimed retrying jobs are still pending work, so they stay
// visible instead of vanishing from the tally.
func ExportVisibleInQueue(job domain.ExportJob) bool {
	return job.Status == domain.ExportQueued || job.Status == domain.ExportRunning || job.Status == domain.ExportRetrying
}
