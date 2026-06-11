package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/izzzzzi/agent-aadb/internal/device"
	"github.com/izzzzzi/agent-aadb/internal/profile"
	"github.com/izzzzzi/agent-aadb/internal/response"
	"github.com/izzzzzi/agent-aadb/internal/session"
	"github.com/spf13/cobra"
)

func newLogcatCommand() *cobra.Command {
	var sid string
	var tag string
	var level string
	var tail int
	var clear bool

	cmd := &cobra.Command{
		Use:   "logcat",
		Short: "Read device logcat output",
		Example: `  aadb logcat -s SID --tail 100
  aadb logcat -s SID --tag ActivityManager --level W
  aadb logcat -s SID --clear`,
		Args: noPositionalArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}
			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found",
					fmt.Sprintf("session %s not found", sid), "")
			}

			if clear {
				adb := device.NewADB(rec.Device.Serial)
				_, _, err := adb.Shell("logcat -c")
				if err != nil {
					return writeError(cmd, "logcat_error", err.Error(), "")
				}
				return writeJSON(cmd, response.OK{"ok": true, "action": "cleared"})
			}

			opts := make(map[string]string)
			if tag != "" {
				opts["tag"] = tag
			}
			if level != "" {
				opts["level"] = level
			}
			if tail > 0 {
				opts["tail"] = fmt.Sprintf("%d", tail)
			}

			stdout, err := device.Logcat(rec.Device.Serial, opts)
			if err != nil {
				return writeError(cmd, "logcat_error", err.Error(), "")
			}

			seq, _ := session.IncrementSeq(sid)
			_ = session.SaveOutput(sid, seq, "stdout", stdout)

			lines := strings.Split(strings.TrimRight(stdout, "\n"), "\n")
			return writeJSON(cmd, response.OK{
				"ok":      true,
				"sid":     sid,
				"seq":     seq,
				"total":   len(lines),
				"content": stdout,
			})
		},
	}

	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	cmd.Flags().StringVar(&tag, "tag", "", "filter by tag (e.g., ActivityManager)")
	cmd.Flags().StringVar(&level, "level", "", "filter by level (V, D, I, W, E, F)")
	cmd.Flags().IntVar(&tail, "tail", 100, "number of lines to show")
	cmd.Flags().BoolVar(&clear, "clear", false, "clear logcat buffer")
	return cmd
}

func newShellCommand() *cobra.Command {
	var sid string
	var timeout int

	cmd := &cobra.Command{
		Use:   "shell",
		Short: "Run a raw ADB shell command",
		Long:  `Runs an arbitrary adb shell command. For session-based paginated output, use 'aadb session exec' instead.`,
		Example: `  aadb shell -s SID -- "dumpsys battery"
  aadb shell -s SID -- "pm list packages -3"
  aadb shell -s SID --timeout 30 -- "dumpsys meminfo"`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}
			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found",
					fmt.Sprintf("session %s not found", sid), "")
			}

			adb := device.NewADB(rec.Device.Serial)
			userCmd := strings.Join(args, " ")
			stdout, stderr, err := adb.Shell(userCmd)

			exitCode := 0
			if err != nil {
				exitCode = 1
			}

			seq, _ := session.IncrementSeq(sid)
			_ = session.SaveOutput(sid, seq, "stdout", stdout)
			_ = session.SaveOutput(sid, seq, "stderr", stderr)

			return writeJSON(cmd, response.OK{
				"ok":         err == nil,
				"sid":        sid,
				"seq":        seq,
				"rc":         exitCode,
				"stdout":     stdout,
				"stderr":     stderr,
				"stdout_lines": len(strings.Split(strings.TrimRight(stdout, "\n"), "\n")),
			})
		},
	}

	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	cmd.Flags().IntVar(&timeout, "timeout", 30, "timeout in seconds")
	return cmd
}

func newFileCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "file",
		Short:         "File operations on device",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return writeInvalidArgs(cmd, "file subcommand required", "list, push, pull")
		},
	}

	cmd.AddCommand(
		newFileListCommand(),
		newFilePushCommand(),
		newFilePullCommand(),
	)
	for _, child := range cmd.Commands() {
		child.SetHelpFunc(writeCommandHelp)
	}
	return cmd
}

func newFileListCommand() *cobra.Command {
	var sid string
	var path string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List files on device",
		Args:  noPositionalArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}
			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found", fmt.Sprintf("session %s not found", sid), "")
			}
			result, err := device.ListFiles(rec.Device.Serial, path)
			if err != nil {
				return writeError(cmd, "file_error", err.Error(), "")
			}
			seq, _ := session.IncrementSeq(sid)
			_ = session.SaveOutput(sid, seq, "stdout", result)
			return writeJSON(cmd, response.OK{
				"ok":   true,
				"sid":  sid,
				"path": path,
				"files": result,
			})
		},
	}

	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	cmd.Flags().StringVar(&path, "path", "/sdcard", "directory path")
	return cmd
}

func newFilePushCommand() *cobra.Command {
	var sid string

	cmd := &cobra.Command{
		Use:   "push",
		Short: "Push a file to device",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}
			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found", fmt.Sprintf("session %s not found", sid), "")
			}
			result, err := device.PushFile(rec.Device.Serial, args[0], args[1])
			if err != nil {
				return writeError(cmd, "file_error", err.Error(), "")
			}
			seq, _ := session.IncrementSeq(sid)
			_ = session.SaveOutput(sid, seq, "stdout", result)
			return writeJSON(cmd, response.OK{
				"ok":     true,
				"sid":    sid,
				"local":  args[0],
				"remote": args[1],
			})
		},
	}

	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	return cmd
}

func newFilePullCommand() *cobra.Command {
	var sid string

	cmd := &cobra.Command{
		Use:   "pull",
		Short: "Pull a file from device",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}
			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found", fmt.Sprintf("session %s not found", sid), "")
			}
			result, err := device.PullFile(rec.Device.Serial, args[0], args[1])
			if err != nil {
				return writeError(cmd, "file_error", err.Error(), "")
			}
			seq, _ := session.IncrementSeq(sid)
			_ = session.SaveOutput(sid, seq, "stdout", result)
			return writeJSON(cmd, response.OK{
				"ok":     true,
				"sid":    sid,
				"remote": args[0],
				"local":  args[1],
			})
		},
	}

	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	return cmd
}

func newDeviceCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "device",
		Short:         "List and inspect devices",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return writeInvalidArgs(cmd, "device subcommand required", "list, info")
		},
	}

	cmd.AddCommand(
		newDeviceListCommand(),
		newDeviceInfoCommand(),
	)
	for _, child := range cmd.Commands() {
		child.SetHelpFunc(writeCommandHelp)
	}
	return cmd
}

func newDeviceListCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List connected devices",
		Args:  noPositionalArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			devices, err := device.ListDevices()
			if err != nil {
				return writeError(cmd, "device_error", err.Error(), "")
			}
			return writeJSON(cmd, response.OK{
				"ok":      true,
				"devices": devices,
				"total":   len(devices),
			})
		},
	}
	return cmd
}

func newDeviceInfoCommand() *cobra.Command {
	var serial string

	cmd := &cobra.Command{
		Use:   "info",
		Short: "Get device information",
		Args:  noPositionalArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if serial == "" {
				serial = autoSelectDevice()
				if serial == "" {
					return writeError(cmd, "device_not_found", "no device connected", "connect a device or specify --serial")
				}
			}
			info, err := device.GetDeviceInfo(serial)
			if err != nil {
				return writeError(cmd, "device_error", err.Error(), "")
			}
			return writeJSON(cmd, response.OK{
				"ok":     true,
				"serial": serial,
				"info":   info,
			})
		},
	}

	cmd.Flags().StringVarP(&serial, "serial", "s", "", "device serial (auto-detected if single device)")
	return cmd
}

func newForwardCommand() *cobra.Command {
	var sid string
	var action string

	cmd := &cobra.Command{
		Use:   "forward",
		Short: "Manage port forwarding",
		Example: `  aadb forward -s SID add tcp:8080 tcp:8080
  aadb forward -s SID list
  aadb forward -s SID remove tcp:8080`,
		Args: cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}
			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found", fmt.Sprintf("session %s not found", sid), "")
			}

			switch action {
			case "list":
				result, err := device.ForwardList(rec.Device.Serial)
				if err != nil {
					return writeError(cmd, "forward_error", err.Error(), "")
				}
				return writeJSON(cmd, response.OK{
					"ok":     true,
					"sid":    sid,
					"forwards": result,
				})
			case "add":
				if len(args) < 2 {
					return writeError(cmd, "invalid_args", "need local and remote ports", "e.g., tcp:8080 tcp:8080")
				}
				result, err := device.Forward(rec.Device.Serial, args[0], args[1])
				if err != nil {
					return writeError(cmd, "forward_error", err.Error(), "")
				}
				return writeJSON(cmd, response.OK{
					"ok":     true,
					"sid":    sid,
					"local":  args[0],
					"remote": args[1],
					"result": result,
				})
			case "remove":
				if len(args) < 1 {
					return writeError(cmd, "invalid_args", "need local port to remove", "e.g., tcp:8080")
				}
				result, err := device.ForwardRemove(rec.Device.Serial, args[0])
				if err != nil {
					return writeError(cmd, "forward_error", err.Error(), "")
				}
				return writeJSON(cmd, response.OK{
					"ok":    true,
					"sid":   sid,
					"local": args[0],
					"result": result,
				})
			default:
				return writeError(cmd, "invalid_args",
					fmt.Sprintf("unknown action: %s", action), "use list, add, or remove")
			}
		},
	}

	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	cmd.Flags().StringVar(&action, "action", "list", "forward action: list, add, remove")
	return cmd
}

func newProfileCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "profile",
		Short:         "Manage device profiles",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return writeInvalidArgs(cmd, "profile subcommand required", "list, show, create, update, delete, exec, apply")
		},
	}

	cmd.AddCommand(
		newProfileListCommand(),
		newProfileShowCommand(),
		newProfileCreateCommand(),
		newProfileUpdateCommand(),
		newProfileDeleteCommand(),
		newProfileExecCommand(),
		newProfileApplyCommand(),
	)
	for _, child := range cmd.Commands() {
		child.SetHelpFunc(writeCommandHelp)
	}
	return cmd
}

func newProfileListCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List profiles",
		Args:  noPositionalArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			profiles, err := profile.List()
			if err != nil {
				return writeError(cmd, "profile_error", err.Error(), "")
			}
			return writeJSON(cmd, response.OK{
				"ok":       true,
				"profiles": profiles,
				"total":    len(profiles),
			})
		},
	}
	return cmd
}

func newProfileShowCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "show",
		Short: "Show profile details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			p, err := profile.Load(args[0])
			if err != nil {
				return writeError(cmd, "profile_not_found", fmt.Sprintf("profile %q not found", args[0]), "")
			}
			return writeJSON(cmd, response.OK{
				"ok":      true,
				"profile": p,
			})
		},
	}
	return cmd
}

func newProfileCreateCommand() *cobra.Command {
	var app, activity, initScript, device, description, orientation string
	var brightness int
	var stayAwake, autoRotate bool
	var tags []string

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a device profile",
		Args:  cobra.ExactArgs(1),
		Long: `Create a named device profile with settings.

Examples:
  aadb profile create gaming --app com.example.game --orientation landscape --stay-awake
  aadb profile create testing --init-script "input keyevent 82" --tags testing,demo
  aadb profile create demo --device emulator-5554 --app com.example --brightness 200`,
		RunE: func(cmd *cobra.Command, args []string) error {
			now := time.Now().UTC().Format(time.RFC3339)
			p := profile.Profile{
				Name:        args[0],
				App:         app,
				Activity:    activity,
				InitScript:  initScript,
				Device:      device,
				Description: description,
				Tags:        tags,
				CreatedAt:   now,
			}

			if orientation != "" || brightness > 0 || cmd.Flags().Changed("stay-awake") {
				p.Screen = &profile.ScreenSettings{
					Orientation: orientation,
					Brightness:  brightness,
					StayAwake:   stayAwake,
					AutoRotate:  autoRotate,
				}
			}

			if err := profile.Save(p); err != nil {
				return writeError(cmd, "profile_error", err.Error(), "")
			}
			return writeJSON(cmd, response.OK{
				"ok":      true,
				"profile": p,
			})
		},
	}

	cmd.Flags().StringVar(&app, "app", "", "package to auto-launch on connect")
	cmd.Flags().StringVar(&activity, "activity", "", "specific activity to launch")
	cmd.Flags().StringVar(&initScript, "init-script", "", "shell commands to run on connect")
	cmd.Flags().StringVar(&device, "device", "", "device serial to auto-connect")
	cmd.Flags().StringVar(&description, "description", "", "human-readable description")
	cmd.Flags().StringVar(&orientation, "orientation", "", "screen orientation (portrait/landscape)")
	cmd.Flags().IntVar(&brightness, "brightness", 0, "screen brightness (0-255, 0=system)")
	cmd.Flags().BoolVar(&stayAwake, "stay-awake", false, "enable stay awake")
	cmd.Flags().BoolVar(&autoRotate, "auto-rotate", true, "enable auto-rotate")
	cmd.Flags().StringSliceVar(&tags, "tags", nil, "comma-separated tags (e.g., gaming,testing,demo)")
	return cmd
}

func newProfileDeleteCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete a profile",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := profile.Delete(args[0]); err != nil {
				return writeError(cmd, "profile_error", err.Error(), "")
			}
			return writeJSON(cmd, response.OK{
				"ok":   true,
				"deleted": args[0],
			})
		},
	}
	return cmd
}

func newProfileUpdateCommand() *cobra.Command {
	var app, activity, initScript, device, description, orientation string
	var brightness int
	var stayAwake, autoRotate bool
	var tags []string

	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update profile fields",
		Args:  cobra.ExactArgs(1),
		Long: `Update specific fields of an existing profile.
Only specified fields are changed.

Examples:
  aadb profile update gaming --app "com.example.game" --orientation landscape
  aadb profile update testing --tags "newtag"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			p, err := profile.Load(args[0])
			if err != nil {
				return writeError(cmd, "profile_not_found", fmt.Sprintf("profile %q not found", args[0]), "")
			}

			if cmd.Flags().Changed("app") { p.App = app }
			if cmd.Flags().Changed("activity") { p.Activity = activity }
			if cmd.Flags().Changed("init-script") { p.InitScript = initScript }
			if cmd.Flags().Changed("device") { p.Device = device }
			if cmd.Flags().Changed("description") { p.Description = description }
			if cmd.Flags().Changed("tags") { p.Tags = tags }

			if cmd.Flags().Changed("orientation") || cmd.Flags().Changed("brightness") ||
				cmd.Flags().Changed("stay-awake") || cmd.Flags().Changed("auto-rotate") {
				if p.Screen == nil {
					p.Screen = &profile.ScreenSettings{}
				}
				if cmd.Flags().Changed("orientation") { p.Screen.Orientation = orientation }
				if cmd.Flags().Changed("brightness") { p.Screen.Brightness = brightness }
				if cmd.Flags().Changed("stay-awake") { p.Screen.StayAwake = stayAwake }
				if cmd.Flags().Changed("auto-rotate") { p.Screen.AutoRotate = autoRotate }
			}

			p.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
			if err := profile.Save(p); err != nil {
				return writeError(cmd, "profile_error", err.Error(), "")
			}
			return writeJSON(cmd, response.OK{
				"ok":      true,
				"profile": p,
				"updated": args[0],
			})
		},
	}

	cmd.Flags().StringVar(&app, "app", "", "package to auto-launch")
	cmd.Flags().StringVar(&activity, "activity", "", "specific activity to launch")
	cmd.Flags().StringVar(&initScript, "init-script", "", "shell commands to run on connect")
	cmd.Flags().StringVar(&device, "device", "", "device serial to auto-connect")
	cmd.Flags().StringVar(&description, "description", "", "human-readable description")
	cmd.Flags().StringVar(&orientation, "orientation", "", "screen orientation (portrait/landscape)")
	cmd.Flags().IntVar(&brightness, "brightness", 0, "screen brightness (0-255, 0=system)")
	cmd.Flags().BoolVar(&stayAwake, "stay-awake", false, "enable stay awake")
	cmd.Flags().BoolVar(&autoRotate, "auto-rotate", true, "enable auto-rotate")
	cmd.Flags().StringSliceVar(&tags, "tags", nil, "comma-separated tags")
	return cmd
}

func newProfileExecCommand() *cobra.Command {
	var sid string

	cmd := &cobra.Command{
		Use:   "exec",
		Short: "Apply profile settings (init, screen, app) to an active session",
		Args:  cobra.ExactArgs(1),
		Long: `Run init script, apply screen settings, and launch the configured app
for a profile against an active session.

Example:
  aadb profile exec gaming -s SID`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}
			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found", fmt.Sprintf("session %s not found", sid), "")
			}
			p, err := profile.Load(args[0])
			if err != nil {
				return writeError(cmd, "profile_not_found", fmt.Sprintf("profile %q not found", args[0]), "")
			}
			adb := device.NewADB(rec.Device.Serial)
			runner := func(cmd string) (string, error) {
				out, _, err := adb.Shell(cmd)
				return out, err
			}
			results := p.Apply(rec.Device.Serial, runner)
			seq, _ := session.IncrementSeq(sid)
			return writeJSON(cmd, response.OK{
				"ok":      true,
				"sid":     sid,
				"seq":     seq,
				"profile": args[0],
				"results": results,
			})
		},
	}

	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	return cmd
}

func newProfileApplyCommand() *cobra.Command {
	var sid string

	cmd := &cobra.Command{
		Use:   "apply",
		Short: "Apply profile settings to a session (alias for profile exec)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}
			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found", fmt.Sprintf("session %s not found", sid), "")
			}
			p, err := profile.Load(args[0])
			if err != nil {
				return writeError(cmd, "profile_not_found", fmt.Sprintf("profile %q not found", args[0]), "")
			}
			adb := device.NewADB(rec.Device.Serial)
			runner := func(cmd string) (string, error) {
				out, _, err := adb.Shell(cmd)
				return out, err
			}
			results := p.Apply(rec.Device.Serial, runner)
			seq, _ := session.IncrementSeq(sid)
			return writeJSON(cmd, response.OK{
				"ok":      true,
				"sid":     sid,
				"seq":     seq,
				"profile": args[0],
				"results": results,
			})
		},
	}

	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	return cmd
}
