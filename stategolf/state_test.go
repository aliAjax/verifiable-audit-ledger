package stategolf

import (
	"github.com/example/verifiable-audit-ledger/internal/application"
	"github.com/example/verifiable-audit-ledger/internal/domain"
	"testing"
)

func TestExportRecoveryReachesTerminal(t *testing.T) {
	retrying := domain.ExportJob{Status: domain.ExportRetrying}
	if !retrying.Active() || !retrying.Recoverable() || !application.ExportVisibleInQueue(retrying) {
		t.Fatal("retrying job vanished")
	}
	running, err := application.TransitionExportState(retrying, domain.ExportRunning)
	if err != nil || running.Status != domain.ExportRunning {
		t.Fatalf("retry recovery failed: job=%+v err=%v", running, err)
	}
	succeeded, err := application.TransitionExportState(running, domain.ExportSucceeded)
	if err != nil {
		t.Fatalf("completion rejected: %v", err)
	}
	succeeded = application.NormalizeExportState(succeeded)
	if succeeded.Status != domain.ExportSucceeded || !succeeded.Terminal() || application.ExportVisibleInQueue(succeeded) {
		t.Fatalf("bad success: %+v", succeeded)
	}
	if regressed, err := application.TransitionExportState(succeeded, domain.ExportRunning); err == nil || regressed.Status != domain.ExportSucceeded {
		t.Fatalf("terminal regression accepted: job=%+v err=%v", regressed, err)
	}
	queued := domain.ExportJob{Status: domain.ExportQueued}
	if skipped, err := application.TransitionExportState(queued, domain.ExportSucceeded); err == nil || skipped.Status != domain.ExportQueued {
		t.Fatalf("queued job skipped running: job=%+v err=%v", skipped, err)
	}
	failed := application.NormalizeExportState(domain.ExportJob{Status: domain.ExportFailed})
	if !failed.Terminal() || failed.Active() || failed.Recoverable() || application.ExportVisibleInQueue(failed) {
		t.Fatalf("failed state is not terminal: %+v", failed)
	}
}
