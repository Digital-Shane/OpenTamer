package app

import (
	"sync"
	"testing"

	"github.com/Digital-Shane/open-tamer/internal/config"
	"github.com/Digital-Shane/open-tamer/internal/core"
)

type fakeTimeMachineBooster struct {
	mu    sync.Mutex
	calls []bool
}

func (booster *fakeTimeMachineBooster) SetTimeMachineBoost(enabled bool) error {
	booster.mu.Lock()
	defer booster.mu.Unlock()
	booster.calls = append(booster.calls, enabled)
	return nil
}

func (booster *fakeTimeMachineBooster) snapshot() []bool {
	booster.mu.Lock()
	defer booster.mu.Unlock()
	return append([]bool(nil), booster.calls...)
}

func TestTimeMachineBoostSyncAndDisableRestore(t *testing.T) {
	booster := &fakeTimeMachineBooster{}
	controller := &Controller{
		timeMachine: booster,
	}

	cfg := config.DefaultConfig()
	cfg.Preferences.ManagementEnabled = true
	cfg.Preferences.TimeMachineBoost = true

	groups := []core.AppGroup{
		{
			ID:        core.AppID{Name: "backupd"},
			Processes: []core.ProcessRef{{ID: core.ProcessID{PID: 999}, Name: "backupd"}},
		},
	}

	controller.syncTimeMachineBoost(cfg, groups)
	calls := booster.snapshot()
	if len(calls) != 1 || !calls[0] {
		t.Fatalf("expected SetTimeMachineBoost(true), got %v", calls)
	}

	controller.syncTimeMachineBoost(cfg, groups)
	if got := len(booster.snapshot()); got != 1 {
		t.Fatalf("expected no duplicate boost call, got %d", got)
	}

	cfg.Preferences.TimeMachineBoost = false
	controller.syncTimeMachineBoost(cfg, groups)
	calls = booster.snapshot()
	if len(calls) != 2 || calls[1] {
		t.Fatalf("expected SetTimeMachineBoost(false), got %v", calls)
	}
}
