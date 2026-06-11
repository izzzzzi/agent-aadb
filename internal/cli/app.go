package cli

import (
	"fmt"

	"github.com/izzzzzi/agent-aadb/internal/device"
	"github.com/izzzzzi/agent-aadb/internal/response"
	"github.com/izzzzzi/agent-aadb/internal/session"
	"github.com/spf13/cobra"
)

func newOpenCommand() *cobra.Command {
	var sid string

	cmd := &cobra.Command{
		Use:   "open",
		Short: "Open a URL or deep link",
		Long: `Open a URL or Android intent URI. For apps with CJK text, deep links bypass keyboard input limits.

Examples:
  aadb open -s SID "https://example.com"
  aadb open -s SID "market://details?id=com.app"`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}

			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found",
					fmt.Sprintf("session %s not found", sid), "")
			}

			url := args[0]
			result, err := device.OpenURL(rec.Device.Serial, url)
			if err != nil {
				return writeError(cmd, "open_error", err.Error(), "")
			}

			seq, _ := session.IncrementSeq(sid)
			_ = session.SaveOutput(sid, seq, "stdout", result)

			return writeJSON(cmd, response.OK{
				"ok":   true,
				"sid":  sid,
				"seq":  seq,
				"url":  url,
			})
		},
	}

	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	return cmd
}

func newAppCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "app",
		Short:         "Manage apps on the device",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return writeInvalidArgs(cmd, "app subcommand required", "list, launch, stop, install, uninstall, info")
		},
	}

	cmd.AddCommand(
		newAppListCommand(),
		newAppLaunchCommand(),
		newAppStopCommand(),
		newAppInstallCommand(),
		newAppUninstallCommand(),
		newAppInfoCommand(),
	)
	for _, child := range cmd.Commands() {
		child.SetHelpFunc(writeCommandHelp)
	}
	return cmd
}

func newAppListCommand() *cobra.Command {
	var sid string
	var all bool

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List installed apps",
		Args:  noPositionalArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}
			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found",
					fmt.Sprintf("session %s not found", sid), "")
			}
			pkgs, err := device.GetPackageList(rec.Device.Serial, all)
			if err != nil {
				return writeError(cmd, "app_error", err.Error(), "")
			}
			return writeJSON(cmd, response.OK{
				"ok":       true,
				"sid":      sid,
				"packages": pkgs,
				"total":    len(pkgs),
			})
		},
	}
	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	cmd.Flags().BoolVarP(&all, "all", "a", false, "include system packages")
	return cmd
}

func newAppLaunchCommand() *cobra.Command {
	var sid string
	var activity string

	cmd := &cobra.Command{
		Use:   "launch",
		Short: "Launch an app",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}
			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found",
					fmt.Sprintf("session %s not found", sid), "")
			}
			result, err := device.LaunchApp(rec.Device.Serial, args[0], activity)
			if err != nil {
				return writeError(cmd, "app_error", err.Error(), "")
			}
			seq, _ := session.IncrementSeq(sid)
			_ = session.SaveOutput(sid, seq, "stdout", result)
			return writeJSON(cmd, response.OK{
				"ok":      true,
				"sid":     sid,
				"seq":     seq,
				"package": args[0],
				"result":  result,
			})
		},
	}
	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	cmd.Flags().StringVar(&activity, "activity", "", "specific activity to launch")
	return cmd
}

func newAppStopCommand() *cobra.Command {
	var sid string

	cmd := &cobra.Command{
		Use:   "stop",
		Short: "Force stop an app",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}
			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found",
					fmt.Sprintf("session %s not found", sid), "")
			}
			result, err := device.ForceStop(rec.Device.Serial, args[0])
			if err != nil {
				return writeError(cmd, "app_error", err.Error(), "")
			}
			seq, _ := session.IncrementSeq(sid)
			_ = session.SaveOutput(sid, seq, "stdout", result)
			return writeJSON(cmd, response.OK{
				"ok":      true,
				"sid":     sid,
				"package": args[0],
			})
		},
	}
	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	return cmd
}

func newAppInstallCommand() *cobra.Command {
	var sid string

	cmd := &cobra.Command{
		Use:   "install",
		Short: "Install an APK",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}
			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found",
					fmt.Sprintf("session %s not found", sid), "")
			}
			result, err := device.InstallAPK(rec.Device.Serial, args[0])
			if err != nil {
				return writeError(cmd, "install_error", err.Error(), "")
			}
			seq, _ := session.IncrementSeq(sid)
			_ = session.SaveOutput(sid, seq, "stdout", result)
			return writeJSON(cmd, response.OK{
				"ok":   true,
				"sid":  sid,
				"path": args[0],
				"result": result,
			})
		},
	}
	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	return cmd
}

func newAppUninstallCommand() *cobra.Command {
	var sid string

	cmd := &cobra.Command{
		Use:   "uninstall",
		Short: "Uninstall an app",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}
			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found",
					fmt.Sprintf("session %s not found", sid), "")
			}
			result, err := device.UninstallPackage(rec.Device.Serial, args[0])
			if err != nil {
				return writeError(cmd, "app_error", err.Error(), "")
			}
			seq, _ := session.IncrementSeq(sid)
			_ = session.SaveOutput(sid, seq, "stdout", result)
			return writeJSON(cmd, response.OK{
				"ok":      true,
				"sid":     sid,
				"package": args[0],
				"result":  result,
			})
		},
	}
	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	return cmd
}

func newAppInfoCommand() *cobra.Command {
	var sid string

	cmd := &cobra.Command{
		Use:   "info",
		Short: "Show app info",
		Args:  cobra.ExactArgs(1),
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
			stdout, _, err := adb.Shell(fmt.Sprintf("dumpsys package %s | head -100", args[0]))
			if err != nil {
				return writeError(cmd, "app_error", err.Error(), "")
			}
			return writeJSON(cmd, response.OK{
				"ok":      true,
				"sid":     sid,
				"package": args[0],
				"info":    stdout,
			})
		},
	}
	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	return cmd
}
