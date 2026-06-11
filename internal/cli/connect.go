package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/izzzzzi/agent-aadb/internal/device"
	"github.com/izzzzzi/agent-aadb/internal/ids"
	"github.com/izzzzzi/agent-aadb/internal/profile"
	"github.com/izzzzzi/agent-aadb/internal/response"
	"github.com/izzzzzi/agent-aadb/internal/session"
	"github.com/izzzzzi/agent-aadb/internal/state"
	"github.com/spf13/cobra"
)

func newConnectCommand() *cobra.Command {
	var serial string
	var name string
	var wireless bool
	var wirelessAddr string
	var profileName string

	cmd := &cobra.Command{
		Use:   "connect",
		Short: "Bootstrap ADB connection and open a device session",
		Example: `  aadb connect --auto -n myphone
  aadb connect -s emulator-5554 -n testing
  aadb connect --wireless 192.168.1.100:5555 -n remote
  aadb connect --profile gaming`,
		Args: noPositionalArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Ensure state dirs exist
			if err := state.EnsureDirs(); err != nil {
				return writeError(cmd, "state_error", err.Error(), "")
			}

			// Determine device serial
			if wireless && wirelessAddr != "" {
				result, err := device.WirelessConnect(wirelessAddr)
				if err != nil {
					return writeError(cmd, "connection_error", err.Error(), "")
				}
				// Extract serial from result
				serial = wirelessAddr
				if strings.Contains(result, "connected to") {
					parts := strings.Fields(result)
					if len(parts) >= 3 {
						serial = strings.TrimSuffix(parts[len(parts)-1], ":")
					}
				}
			} else if serial == "" {
				// Auto-detect
				serial = autoSelectDevice()
				if serial == "" {
					return writeError(cmd, "device_not_found",
						"no device connected",
						"connect a device via USB or start an emulator, or use -s SERIAL")
				}
			}

			// Check device is reachable
			if !device.IsDeviceAvailable(serial) {
				return writeError(cmd, "device_not_found",
					fmt.Sprintf("device %s is not reachable", serial),
					"check USB connection and USB debugging")
			}

			// Get device info
			info, err := device.GetDeviceInfo(serial)
			if err != nil {
				// Non-fatal - use minimal info
				info = session.DeviceInfo{Serial: serial}
			}

			// Generate session ID
			sid, err := ids.New()
			if err != nil {
				return writeError(cmd, "internal_error", "failed to generate session id", "")
			}

			if name == "" {
				if info.Model != "" {
					name = info.Model
				} else {
					name = serial
				}
			}

			// Create session record
			rec := session.NewRecord(sid, name, info)
			if err := session.Save(rec); err != nil {
				return writeError(cmd, "state_error", err.Error(), "")
			}

			// Apply profile if specified
			var profileResults map[string]string
			var profileUsed string
			if profileName != "" {
				p, pErr := profile.Load(profileName)
				if pErr != nil {
					return writeError(cmd, "profile_not_found", fmt.Sprintf("profile %q not found", profileName), "")
				}
				profileUsed = profileName
				adb := device.NewADB(serial)
				runner := func(cmd string) (string, error) {
					out, _, err := adb.Shell(cmd)
					return out, err
				}
				profileResults = p.Apply(serial, runner)
				if name == "" && p.App != "" {
					name = p.App
				}
				if name == "" && p.Description != "" {
					name = p.Description
				}
			}

			resp := response.OK{
				"ok":      true,
				"sid":     sid,
				"session": name,
				"device": map[string]any{
					"serial":       serial,
					"product":      info.Product,
					"model":        info.Model,
					"manufacturer": info.Manufacturer,
					"android":      info.AndroidVer,
					"api_level":    info.APILevel,
					"battery":      info.BatteryLevel,
					"screen":       info.ScreenSize,
					"orientation":  info.Orientation,
				},
				"next_commands": map[string]string{
					"exec":    fmt.Sprintf("aadb session exec -s %s -- \"<command>\"", sid),
					"read":    fmt.Sprintf("aadb session read -s %s --seq 1 --limit 50", sid),
					"observe": fmt.Sprintf("aadb observe -s %s --width 540", sid),
					"close":   fmt.Sprintf("aadb session close -s %s", sid),
				},
				"created_at": rec.CreatedAt.Format(time.RFC3339),
			}
			if profileUsed != "" {
				resp["profile"] = profileUsed
				resp["profile_results"] = profileResults
			}

			return writeJSON(cmd, resp)
		},
	}

	cmd.Flags().StringVarP(&serial, "serial", "s", "", "device serial (auto-detected if omitted with single device)")
	cmd.Flags().StringVarP(&name, "name", "n", "", "session name")
	cmd.Flags().BoolVar(&wireless, "wireless", false, "connect via wireless ADB")
	cmd.Flags().StringVar(&wirelessAddr, "addr", "", "wireless device address (IP:PORT)")
	cmd.Flags().StringVar(&profileName, "profile", "", "device profile to apply on connect")
	return cmd
}
