package cli

import (
	"github.com/izzzzzi/agent-aadb/internal/agenthelp"
	"github.com/izzzzzi/agent-aadb/internal/doctor"
	"github.com/izzzzzi/agent-aadb/internal/response"
	"github.com/spf13/cobra"
)

func newDoctorCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Verify environment and device connectivity",
		Args:  noPositionalArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			serial := autoSelectDevice()
			checks := doctor.Run(serial)
			allPassed := true
			for _, c := range checks {
				if !c.Passed {
					allPassed = false
					break
				}
			}

			return writeJSON(cmd, response.OK{
				"ok":     allPassed,
				"checks": checks,
				"all_passed": allPassed,
			})
		},
	}
	return cmd
}

func newVersionCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Args:  noPositionalArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return writeJSON(cmd, response.OK{
				"ok":      true,
				"tool":    "aadb",
				"version": "0.1.0",
				"language": "go",
			})
		},
	}
	return cmd
}

func newPromptCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "prompt",
		Short: "Print agent prompt instructions (JSON)",
		Args:  noPositionalArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return writeJSON(cmd, agenthelp.Prompt())
		},
	}
	return cmd
}
