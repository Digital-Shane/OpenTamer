package policy

import (
	"testing"

	"github.com/Digital-Shane/open-tamer/internal/core"
)

func TestEvaluateSystemPolicyReactiveThermalThrottling(t *testing.T) {
	prefs := core.GlobalPreferences{
		ManagementEnabled:         true,
		ReactiveThermalThrottling: true,
	}

	cool := EvaluateSystemPolicy(prefs, core.SystemPolicyState{
		ThermalLevel:        0,
		MemoryPressureLevel: 0,
	})
	if !cool.ManagementBlocked || cool.BlockReason != core.ControlReasonThermalPolicy {
		t.Fatalf("cool state = %+v, want blocked by thermal_policy", cool)
	}

	warm := EvaluateSystemPolicy(prefs, core.SystemPolicyState{
		ThermalLevel:        1,
		MemoryPressureLevel: 0,
	})
	if warm.ManagementBlocked {
		t.Fatalf("warm state = %+v, want management allowed", warm)
	}

	pressured := EvaluateSystemPolicy(prefs, core.SystemPolicyState{
		ThermalLevel:        0,
		MemoryPressureLevel: 1,
	})
	if pressured.ManagementBlocked {
		t.Fatalf("pressured state = %+v, want management allowed", pressured)
	}
}
