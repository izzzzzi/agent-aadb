package doctor

import (
	"fmt"
	"os/exec"
	"strings"
)

type Check struct {
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Message string `json:"message,omitempty"`
}

func Run(serial string) []Check {
	checks := []Check{
		checkADB(),
		checkADBDevices(),
	}

	if serial != "" {
		checks = append(checks, checkDeviceReachable(serial))
	}

	return checks
}

func checkADB() Check {
	path, err := exec.LookPath("adb")
	if err != nil {
		return Check{
			Name:    "adb_installed",
			Passed:  false,
			Message: "adb not found in PATH. Install Android SDK platform-tools",
		}
	}
	return Check{
		Name:    "adb_installed",
		Passed:  true,
		Message: fmt.Sprintf("adb found at %s", path),
	}
}

func checkADBDevices() Check {
	cmd := exec.Command("adb", "devices")
	out, err := cmd.Output()
	if err != nil {
		return Check{
			Name:    "adb_devices",
			Passed:  false,
			Message: fmt.Sprintf("adb devices failed: %s", err),
		}
	}
	lines := strings.Split(string(out), "\n")
	// Skip first line ("List of devices attached")
	count := 0
	for _, line := range lines[1:] {
		line = strings.TrimSpace(line)
		if strings.HasSuffix(line, "\tdevice") || strings.Contains(line, " device") {
			count++
		}
	}
	return Check{
		Name:    "adb_devices",
		Passed:  count > 0,
		Message: fmt.Sprintf("%d device(s) connected", count),
	}
}

func checkDeviceReachable(serial string) Check {
	cmd := exec.Command("adb", "-s", serial, "get-state")
	out, err := cmd.Output()
	if err != nil {
		return Check{
			Name:    fmt.Sprintf("device_%s", serial),
			Passed:  false,
			Message: fmt.Sprintf("device %s not reachable: %s", serial, err),
		}
	}
	return Check{
		Name:    fmt.Sprintf("device_%s", serial),
		Passed:  strings.TrimSpace(string(out)) == "device",
		Message: fmt.Sprintf("device %s is online", serial),
	}
}
