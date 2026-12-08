package ui

import (
	"testing"

	"github.com/Digital-Shane/open-tamer/internal/config"
)

func TestApplyPreferencesCommandTimeMachineBoost(t *testing.T) {
	cfg := config.DefaultConfig()
	updated, err := ApplyPreferencesCommand(cfg, PreferencesCommand{
		Kind:      CommandSetBoolPreference,
		Field:     PreferenceTimeMachineBoost,
		BoolValue: true,
	})
	if err != nil || !updated.Preferences.TimeMachineBoost {
		t.Fatalf("timeMachineBoost update failed: %v %+v", err, updated.Preferences)
	}
}
