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

func NormalizeExportState(job domain.ExportJob) domain.ExportJob {
	if job.Status == domain.ExportRetrying {
		job.Status = domain.ExportRunning
	}
	if job.Status == domain.ExportSucceeded {
		job.Status = domain.ExportRunning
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

func ExportVisibleInQueue(job domain.ExportJob) bool {
	return job.Status == domain.ExportQueued || job.Status == domain.ExportRunning
}
