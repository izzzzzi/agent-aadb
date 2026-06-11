package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/izzzzzi/agent-aadb/internal/device"
	"github.com/izzzzzi/agent-aadb/internal/response"
	"github.com/izzzzzi/agent-aadb/internal/session"
	"github.com/izzzzzi/agent-aadb/internal/state"
	"github.com/spf13/cobra"
)

func newSessionCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "session",
		Short:         "Manage device sessions",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return writeInvalidArgs(cmd, "session subcommand required", "run aadb session --help")
		},
	}

	cmd.AddCommand(
		newSessionExecCommand(),
		newSessionReadCommand(),
		newSessionCloseCommand(),
		newSessionListCommand(),
		newSessionGCCommand(),
	)
	// Set custom help for session subcommands
	for _, child := range cmd.Commands() {
		child.SetHelpFunc(writeCommandHelp)
	}
	return cmd
}

func newSessionExecCommand() *cobra.Command {
	var sid string

	cmd := &cobra.Command{
		Use:           "exec -- <command>",
		Short:         "Execute a shell command in the session",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}

			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found",
					fmt.Sprintf("session %s not found or closed", sid), "use aadb session list")
			}

			userCmd := strings.Join(args, " ")
			adb := device.NewADB(rec.Device.Serial)

			seq, err := session.IncrementSeq(sid)
			if err != nil {
				return writeError(cmd, "session_error", err.Error(), "")
			}

			stdout, stderr, execErr := adb.Shell(userCmd)
			exitCode := 0
			if execErr != nil {
				// Extract exit code if possible
				if strings.Contains(execErr.Error(), "exit status") {
					parts := strings.Fields(execErr.Error())
					if len(parts) >= 3 {
						if code, err := strconv.Atoi(parts[len(parts)-1]); err == nil {
							exitCode = code
						}
					}
				}
				if exitCode == 0 {
					exitCode = 1
				}
			}

			// Save output for paginated reading
			_ = session.SaveOutput(sid, seq, "stdout", stdout)
			_ = session.SaveOutput(sid, seq, "stderr", stderr)

			stdoutLines := len(strings.Split(strings.TrimRight(stdout, "\n"), "\n"))
			if stdout == "" {
				stdoutLines = 0
			}
			stderrLines := len(strings.Split(strings.TrimRight(stderr, "\n"), "\n"))
			if stderr == "" {
				stderrLines = 0
			}

			return writeJSON(cmd, response.OK{
				"ok":           true,
				"sid":          sid,
				"session":      rec.Name,
				"seq":          seq,
				"rc":           exitCode,
				"stdout_lines": stdoutLines,
				"stderr_lines": stderrLines,
			})
		},
	}

	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	return cmd
}

func newSessionReadCommand() *cobra.Command {
	var sid string
	var seq int
	var stream string
	var offset int
	var limit int
	var raw bool

	cmd := &cobra.Command{
		Use:           "read",
		Short:         "Read paginated session command output",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          noPositionalArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}
			if seq < 1 {
				return writeError(cmd, "invalid_args", "--seq is required (>=1)", "")
			}
			if stream != "stdout" && stream != "stderr" {
				return writeError(cmd, "invalid_args", "--stream must be stdout or stderr", "")
			}
			if offset < 0 || limit < 1 {
				return writeError(cmd, "invalid_args", "invalid pagination values", "")
			}

			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found",
					fmt.Sprintf("session %s not found", sid), "")
			}

			content, total, hasMore, err := session.ReadOutput(sid, seq, stream, offset, limit)
			if err != nil {
				return writeError(cmd, "output_not_found", err.Error(), "")
			}

			if raw {
				_, _ = cmd.OutOrStdout().Write([]byte(content))
				return nil
			}

			return writeJSON(cmd, response.OK{
				"ok":          true,
				"sid":         sid,
				"session":     rec.Name,
				"seq":         seq,
				"stream":      stream,
				"offset":      offset,
				"limit":       limit,
				"total_lines": total,
				"has_more":    hasMore,
				"content":     content,
			})
		},
	}

	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	cmd.Flags().IntVar(&seq, "seq", 0, "command sequence number")
	cmd.Flags().StringVar(&stream, "stream", "stdout", "output stream (stdout|stderr)")
	cmd.Flags().IntVar(&offset, "offset", 0, "line offset")
	cmd.Flags().IntVar(&limit, "limit", 50, "line limit")
	cmd.Flags().BoolVar(&raw, "raw", false, "print only content without JSON")
	return cmd
}

func newSessionCloseCommand() *cobra.Command {
	var sid string

	cmd := &cobra.Command{
		Use:           "close",
		Short:         "Close a device session",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          noPositionalArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}

			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found",
					fmt.Sprintf("session %s not found", sid), "")
			}

			if err := session.UpdateState(sid, "closed"); err != nil {
				return writeError(cmd, "state_error", err.Error(), "")
			}

			return writeJSON(cmd, response.OK{
				"ok":      true,
				"sid":     sid,
				"session": rec.Name,
				"state":   "closed",
			})
		},
	}

	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	return cmd
}

func newSessionListCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "list",
		Short:         "List all sessions",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          noPositionalArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			sessions := session.List()
			active := 0
			for _, s := range sessions {
				if s.State == "active" {
					active++
				}
			}
			return writeJSON(cmd, response.OK{
				"ok":       true,
				"sessions": sessions,
				"total":    len(sessions),
				"active":   active,
			})
		},
	}
	return cmd
}

func newSessionGCCommand() *cobra.Command {
	var execute bool

	cmd := &cobra.Command{
		Use:           "gc",
		Short:         "Clean up closed or stale sessions",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          noPositionalArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			sessions := session.List()
			var candidates []string
			var removed []string

			for _, s := range sessions {
				if s.State != "active" {
					candidates = append(candidates, s.SID)
					if execute {
						if err := session.Remove(s.SID); err == nil {
							removed = append(removed, s.SID)
						}
					}
				}
			}

			return writeJSON(cmd, response.OK{
				"ok":         true,
				"dry_run":    !execute,
				"candidates": candidates,
				"removed":    removed,
			})
		},
	}

	cmd.Flags().BoolVar(&execute, "execute", false, "actually remove stale sessions")
	return cmd
}

// stateBaseDir returns the base directory for aadb state.
func stateBaseDir() string {
	return state.BaseDir()
}
