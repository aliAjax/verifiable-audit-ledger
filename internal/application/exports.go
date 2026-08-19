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
	return s.store.GetExport(ctx, space, ledger, id)
}
