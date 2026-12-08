//go:build darwin

package policy

import (
	"fmt"
	"os/exec"
	"strings"
)

type TimeMachineBooster struct{}

func NewTimeMachineBooster() *TimeMachineBooster {
	return &TimeMachineBooster{}
}

// SetTimeMachineBoost toggles macOS low-priority I/O throttling for Time Machine backups.
func (booster *TimeMachineBooster) SetTimeMachineBoost(enabled bool) error {
	value := "debug.lowpri_throttle_enabled=1"
	if enabled {
		value = "debug.lowpri_throttle_enabled=0"
	}
	output, err := exec.Command("/usr/sbin/sysctl", "-w", value).CombinedOutput()
	if err != nil {
		detail := strings.TrimSpace(string(output))
		if detail != "" {
			return fmt.Errorf("sysctl %s: %w (%s)", value, err, detail)
		}
		return fmt.Errorf("sysctl %s: %w", value, err)
	}
	return nil
}
