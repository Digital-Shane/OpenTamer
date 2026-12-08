package policy

import (
	"testing"
	"time"

	"github.com/Digital-Shane/open-tamer/internal/core"
)

func TestSchedulerAutoTameUnmanagedBackgroundHog(t *testing.T) {
	scheduler := NewScheduler()
	now := time.Unix(1000, 0)
	hog := core.AppGroup{
		ID:              core.AppID{Name: "HeavyIndexer", BundleID: "com.example.indexer"},
		Kind:            core.AppKindUserApp,
		Controllability: core.ControllabilityNormal,
		Processes: []core.ProcessRef{
			{ID: core.ProcessID{PID: 4201, StartTime: now.Add(-time.Minute)}, Name: "HeavyIndexer"},
		},
	}
	other := core.AppGroup{
		ID:              core.AppID{Name: "Editor", BundleID: "com.example.editor"},
		Kind:            core.AppKindUserApp,
		Controllability: core.ControllabilityNormal,
		Processes: []core.ProcessRef{
			{ID: core.ProcessID{PID: 4202, StartTime: now.Add(-time.Minute)}, Name: "Editor"},
		},
	}

	prefs := core.GlobalPreferences{
		ManagementEnabled:  true,
		CPULimiterEnabled:  true,
		AutoTameEnabled:    true,
		AutoTameThreshold:  25,
		AutoTameCPUPercent: 15,
	}

	result := scheduler.Evaluate(SchedulerInput{
		Groups: []core.AppGroup{hog, other},
		AppSamples: []core.AppCPUSample{
			{AppID: hog.ID, CPUPercent: 45, SampledAt: now, SampleWindow: 3 * time.Second},
			{AppID: other.ID, CPUPercent: 5, SampledAt: now, SampleWindow: 3 * time.Second},
		},
		Preferences: prefs,
		Frontmost:   other.ID,
		Now:         now,
	})

	var limited bool
	for _, action := range result.Actions {
		if action.AppID.Matches(hog.ID) && action.Type == core.ControlActionLimitCPU {
			limited = true
		}
	}
	if !limited {
		t.Fatalf("expected AutoTame ControlActionLimitCPU for background hog, got %+v", result.Actions)
	}

	focusResult := scheduler.Evaluate(SchedulerInput{
		Groups: []core.AppGroup{hog, other},
		AppSamples: []core.AppCPUSample{
			{AppID: hog.ID, CPUPercent: 45, SampledAt: now.Add(time.Second), SampleWindow: time.Second},
		},
		Preferences: prefs,
		Runtime:     result.Runtime,
		Frontmost:   hog.ID,
		Now:         now.Add(time.Second),
	})
	if focusResult.Statuses[hog.ID.Key()] == core.AppStatusCPULimited {
		t.Fatalf("expected focused app to be released from AutoTame, status=%s", focusResult.Statuses[hog.ID.Key()])
	}
}
