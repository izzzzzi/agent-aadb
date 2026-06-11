package cli

import (
	"encoding/base64"
	"fmt"
	"os"

	"github.com/izzzzzi/agent-aadb/internal/device"
	"github.com/izzzzzi/agent-aadb/internal/response"
	"github.com/izzzzzi/agent-aadb/internal/session"
	"github.com/spf13/cobra"
)

func newScreenCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "screen",
		Short:         "Control device screen",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return writeInvalidArgs(cmd, "screen subcommand required", "on, off, status, unlock, rotation, screenshot")
		},
	}

	cmd.AddCommand(
		newScreenOnCommand(),
		newScreenOffCommand(),
		newScreenStatusCommand(),
		newScreenRotationCommand(),
		newScreenshotCommand(),
	)
	for _, child := range cmd.Commands() {
		child.SetHelpFunc(writeCommandHelp)
	}
	return cmd
}

func newScreenOnCommand() *cobra.Command {
	var sid string
	cmd := &cobra.Command{
		Use:   "on",
		Short: "Turn screen on",
		Args:  noPositionalArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return screenAction(cmd, sid, "on")
		},
	}
	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	return cmd
}

func newScreenOffCommand() *cobra.Command {
	var sid string
	cmd := &cobra.Command{
		Use:   "off",
		Short: "Turn screen off",
		Args:  noPositionalArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return screenAction(cmd, sid, "off")
		},
	}
	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	return cmd
}

func newScreenStatusCommand() *cobra.Command {
	var sid string
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Check screen status",
		Args:  noPositionalArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}
			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found", fmt.Sprintf("session %s not found", sid), "")
			}
			on, err := device.ScreenState(rec.Device.Serial)
			if err != nil {
				return writeError(cmd, "screen_error", err.Error(), "")
			}
			return writeJSON(cmd, response.OK{
				"ok":     true,
				"sid":    sid,
				"on":     on,
				"status": map[bool]string{true: "on", false: "off"}[on],
			})
		},
	}
	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	return cmd
}

func newScreenRotationCommand() *cobra.Command {
	var sid string
	cmd := &cobra.Command{
		Use:   "rotation",
		Short: "Get or set screen rotation",
		Long:  "With no arg, shows current rotation. With arg, sets rotation: portrait, landscape, portrait_reverse, landscape_reverse, or 0-3.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}
			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found", fmt.Sprintf("session %s not found", sid), "")
			}

			if len(args) == 0 {
				// Get current rotation
				info, err := device.GetDeviceInfo(rec.Device.Serial)
				if err != nil {
					return writeError(cmd, "device_error", err.Error(), "")
				}
				return writeJSON(cmd, response.OK{
					"ok":        true,
					"sid":       sid,
					"rotation":  info.Orientation,
				})
			}

			result, err := device.SetRotation(rec.Device.Serial, args[0])
			if err != nil {
				return writeError(cmd, "screen_error", err.Error(), "")
			}
			seq, _ := session.IncrementSeq(sid)
			_ = session.SaveOutput(sid, seq, "stdout", result)
			return writeJSON(cmd, response.OK{
				"ok":       true,
				"sid":      sid,
				"seq":      seq,
				"rotation": args[0],
			})
		},
	}
	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	return cmd
}

func newScreenshotCommand() *cobra.Command {
	var sid string
	var file string

	cmd := &cobra.Command{
		Use:   "screenshot",
		Short: "Capture a screenshot",
		Args:  noPositionalArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}
			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found", fmt.Sprintf("session %s not found", sid), "")
			}

			data, err := device.TakeScreenshot(rec.Device.Serial)
			if err != nil {
				return writeError(cmd, "screenshot_error", err.Error(), "")
			}

			if file != "" {
				if err := writeFile(file, data); err != nil {
					return writeError(cmd, "file_error", err.Error(), "")
				}
				return writeJSON(cmd, response.OK{
					"ok":   true,
					"sid":  sid,
					"file": file,
					"size": len(data),
				})
			}

			return writeJSON(cmd, response.OK{
				"ok":         true,
				"sid":        sid,
				"screenshot": base64.StdEncoding.EncodeToString(data),
				"size":       len(data),
				"mime":       "image/png",
			})
		},
	}

	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	cmd.Flags().StringVar(&file, "file", "", "save to file instead of base64")
	return cmd
}

func screenAction(cmd *cobra.Command, sid, action string) error {
	if sid == "" {
		return writeError(cmd, "invalid_args", "--sid is required", "")
	}
	rec, ok := session.Get(sid)
	if !ok {
		return writeError(cmd, "session_not_found", fmt.Sprintf("session %s not found", sid), "")
	}

	var err error
	var result string
	switch action {
	case "on":
		result, err = device.ScreenOn(rec.Device.Serial)
	case "off":
		result, err = device.ScreenOff(rec.Device.Serial)
	}
	if err != nil {
		return writeError(cmd, "screen_error", err.Error(), "")
	}

	seq, _ := session.IncrementSeq(sid)
	_ = session.SaveOutput(sid, seq, "stdout", result)
	return writeJSON(cmd, response.OK{
		"ok":     true,
		"sid":    sid,
		"seq":    seq,
		"action": action,
	})
}

// writeFile is a helper to write binary data to a file.
func writeFile(path string, data []byte) error {
	return os.WriteFile(path, data, 0o600)
}
