package cli

import (
	"strings"

	"github.com/izzzzzi/agent-aadb/internal/device"
)

func deviceList() ([]string, error) {
	return device.ListDevices()
}

func autoSelectDevice() string {
	devices, err := device.ListDevices()
	if err != nil || len(devices) == 0 {
		return ""
	}
	return devices[0]
}

// deviceModel returns the device model for context display.
func deviceModel(serial string) string {
	adb := device.NewADB(serial)
	stdout, _, _ := adb.Shell("getprop ro.product.model")
	return strings.TrimSpace(stdout)
}
