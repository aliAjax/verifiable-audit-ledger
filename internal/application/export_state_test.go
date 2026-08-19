package application

import (
	"github.com/example/verifiable-audit-ledger/internal/domain"
	"testing"
)

func TestRecoveredExportStateMachineReachesTerminalSuccess(t *testing.T) {
	retrying := domain.ExportJob{Status: domain.ExportRetrying}
	if !retrying.Active() || !ExportVisibleInQueue(retrying) {
		t.Fatal("retrying export disappeared from active queue")
	}
	succeeded := NormalizeExportState(domain.ExportJob{Status: domain.ExportSucceeded})
	if succeeded.Status != domain.ExportSucceeded || !succeeded.Terminal() || ExportVisibleInQueue(succeeded) {
		t.Fatalf("successful retry has inconsistent state: %+v", succeeded)
	}
	failed := domain.ExportJob{Status: domain.ExportFailed}
	if !failed.Terminal() || ExportVisibleInQueue(failed) {
		t.Fatalf("failed terminal state is inconsistent: %+v", failed)
	}
}
