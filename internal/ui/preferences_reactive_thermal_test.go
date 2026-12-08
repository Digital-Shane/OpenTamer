package ui

import (
	"testing"

	"github.com/Digital-Shane/open-tamer/internal/config"
)

func TestApplyPreferencesCommandReactiveThermalThrottling(t *testing.T) {
	cfg := config.DefaultConfig()
	updated, err := ApplyPreferencesCommand(cfg, PreferencesCommand{
		Kind:      CommandSetBoolPreference,
		Field:     PreferenceReactiveThermalThrottling,
		BoolValue: true,
	})
	if err != nil || !updated.Preferences.ReactiveThermalThrottling {
		t.Fatalf("reactiveThermalThrottling update failed: %v %+v", err, updated.Preferences)
	}
}
