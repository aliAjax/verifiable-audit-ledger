package postgres

import (
	"context"
	"errors"
	"github.com/example/verifiable-audit-ledger/internal/domain"
	"github.com/jackc/pgx/v5"
	"time"
)

func (s *Store) CreateScan(ctx context.Context, v domain.IntegrityScan) (domain.IntegrityScan, error) {
	_, e := s.pool.Exec(ctx, "INSERT INTO integrity_scans(id,ledger_id,start_sequence,end_sequence,status,detail,created_at) VALUES($1,$2,$3,$4,$5,$6,$7)", v.ID, v.LedgerID, v.StartSequence, v.EndSequence, v.Status, v.Detail, v.CreatedAt)
	return v, e
}
func (s *Store) CompleteScan(ctx context.Context, id, status, detail string) error {
	_, e := s.pool.Exec(ctx, "UPDATE integrity_scans SET status=$2,detail=$3,completed_at=now() WHERE id=$1", id, status, detail)
	return e
}
func scanExport(row pgx.Row) (domain.ExportJob, error) {
	var v domain.ExportJob
	e := row.Scan(&v.ID, &v.LedgerID, &v.StartSequence, &v.EndSequence, &v.Status, &v.OutputPath, &v.ManifestPath, &v.Error, &v.CreatedAt, &v.UpdatedAt)
	if errors.Is(e, pgx.ErrNoRows) {
		e = domain.ErrNotFound
	}
	return v, e
}

const exportColumns = "id,ledger_id,start_sequence,end_sequence,status,COALESCE(output_path,''),COALESCE(manifest_path,''),error,created_at,updated_at"

func (s *Store) CreateExport(ctx context.Context, space string, v domain.ExportJob) (domain.ExportJob, error) {
	_, e := s.pool.Exec(ctx, "INSERT INTO export_jobs(id,ledger_id,start_sequence,end_sequence,status,created_at,updated_at) SELECT $1,$2,$3,$4,$5,$6,$7 WHERE EXISTS(SELECT 1 FROM ledgers WHERE id=$2 AND space_id=$8)", v.ID, v.LedgerID, v.StartSequence, v.EndSequence, v.Status, v.CreatedAt, v.UpdatedAt, space)
	return v, e
}
func (s *Store) GetExport(ctx context.Context, space, ledger, id string) (domain.ExportJob, error) {
	return scanExport(s.pool.QueryRow(ctx, "SELECT "+exportColumns+" FROM export_jobs e WHERE id=$1 AND ledger_id=$2 AND EXISTS(SELECT 1 FROM ledgers l WHERE l.id=e.ledger_id AND l.space_id=$3)", id, ledger, space))
}
func (s *Store) ClaimExport(ctx context.Context) (domain.ExportJob, error) {
	var v domain.ExportJob
	e := s.WithTx(ctx, func(tx pgx.Tx) error {
		row := tx.QueryRow(ctx, "SELECT "+exportColumns+" FROM export_jobs WHERE status IN ('queued','running') ORDER BY CASE status WHEN 'running' THEN 0 ELSE 1 END,created_at LIMIT 1 FOR UPDATE SKIP LOCKED")
		x, e := scanExport(row)
		if e != nil {
			return e
		}
		v = x
		_, e = tx.Exec(ctx, "UPDATE export_jobs SET status='running',updated_at=now() WHERE id=$1", v.ID)
		return e
	})
	return v, e
}

var claimableStatusOrder = []string{"queued", "running"}

func ClaimableExportStatus(status string, includeInterrupted bool) bool {
	switch status {
	case "queued":
		return true
	case "running":
		// A running job is mid-flight; only reclaim it when we are sweeping
		// interrupted jobs left behind by a crashed worker.
		return includeInterrupted
	default:
		return false
	}
}

func ClaimableExportStatuses(includeInterrupted bool) []string {
	// Build a fresh slice so callers cannot mutate the package-level order.
	statuses := make([]string, 0, len(claimableStatusOrder))
	for _, status := range claimableStatusOrder {
		if ClaimableExportStatus(status, includeInterrupted) {
			statuses = append(statuses, status)
		}
	}
	return statuses
}

func claimableStatuses(includeInterrupted bool) []string {
	return ClaimableExportStatuses(includeInterrupted)
}
func (s *Store) CompleteExport(ctx context.Context, id, status, out, manifest, message string) error {
	_, e := s.pool.Exec(ctx, "UPDATE export_jobs SET status=$2,output_path=$3,manifest_path=$4,error=$5,updated_at=now() WHERE id=$1", id, status, out, manifest, message)
	return e
}
func (s *Store) QueueDepth(ctx context.Context) (int64, error) {
	var n int64
	e := s.pool.QueryRow(ctx, "SELECT count(*) FROM export_jobs WHERE status IN ('queued','running')").Scan(&n)
	return n, e
}

var _ = time.Now
