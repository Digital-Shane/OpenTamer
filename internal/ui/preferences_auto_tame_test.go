package ui

import (
	"testing"

	"github.com/Digital-Shane/open-tamer/internal/config"
)

func TestApplyPreferencesCommandAutoTame(t *testing.T) {
	cfg := config.DefaultConfig()
	var err error
	cfg, err = ApplyPreferencesCommand(cfg, PreferencesCommand{
		Kind:      CommandSetBoolPreference,
		Field:     PreferenceAutoTameEnabled,
		BoolValue: true,
	})
	if err != nil || !cfg.Preferences.AutoTameEnabled {
		t.Fatalf("autoTameEnabled update failed: %v %+v", err, cfg.Preferences)
	}

	cfg, err = ApplyPreferencesCommand(cfg, PreferencesCommand{
		Kind:       CommandSetFloatPreference,
		Field:      PreferenceAutoTameThreshold,
		FloatValue: 30,
	})
	if err != nil || cfg.Preferences.AutoTameThreshold != 30 {
		t.Fatalf("autoTameThreshold update failed: %v %+v", err, cfg.Preferences)
	}

	cfg, err = ApplyPreferencesCommand(cfg, PreferencesCommand{
		Kind:       CommandSetFloatPreference,
		Field:      PreferenceAutoTameCPUPercent,
		FloatValue: 12,
	})
	if err != nil || cfg.Preferences.AutoTameCPUPercent != 12 {
		t.Fatalf("autoTameCPUPercent update failed: %v %+v", err, cfg.Preferences)
	}
}
