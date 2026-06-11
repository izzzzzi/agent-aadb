package cli

import (
	"fmt"
	"time"

	"github.com/izzzzzi/agent-aadb/internal/device"
	"github.com/izzzzzi/agent-aadb/internal/response"
	"github.com/izzzzzi/agent-aadb/internal/session"
	"github.com/izzzzzi/agent-aadb/internal/ui"
	"github.com/spf13/cobra"
)

func newWaitCommand() *cobra.Command {
	var sid string
	var text string
	var ref string
	var resourceID string
	var gone bool
	var timeoutMs int
	var intervalMs int

	cmd := &cobra.Command{
		Use:   "wait",
		Short: "Wait for an element to appear or disappear",
		Long: `Wait blocks until a UI element matches the criteria, or the timeout expires.

Examples:
  aadb wait -s SID --text "Submit" --timeout 10000
  aadb wait -s SID --ref @e1 --timeout 5000
  aadb wait -s SID --text "Loading..." --gone --timeout 15000`,
		Args: noPositionalArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}
			if text == "" && ref == "" && resourceID == "" {
				return writeError(cmd, "invalid_args",
					"specify --text, --ref, or --resource-id to wait for",
					"example: aadb wait -s SID --text \"Submit\" --timeout 10000")
			}

			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found",
					fmt.Sprintf("session %s not found", sid), "")
			}

			deadline := time.Now().Add(time.Duration(timeoutMs) * time.Millisecond)
			pollInterval := time.Duration(intervalMs) * time.Millisecond

			found := false
			polls := 0

			for time.Now().Before(deadline) {
				polls++

				// Get UI hierarchy
				uiXML, err := device.DumpUIHierarchyToFile(rec.Device.Serial)
				if err != nil {
					// If UI dump fails (e.g., device locked), wait and retry
					time.Sleep(pollInterval)
					continue
				}

				snapshot, parseErr := ui.ParseUIXML(uiXML)
				if parseErr != nil {
					time.Sleep(pollInterval)
					continue
				}

				var match *ui.Element

				switch {
				case ref != "":
					match = snapshot.FindElementByRef(ref)
				case text != "":
					match = snapshot.FindElementByText(text)
				case resourceID != "":
					match = snapshot.FindElementByResourceID(resourceID)
				}

				if gone {
					// We want the element to DISAPPEAR
					if match == nil {
						found = true
						break
					}
				} else {
					// We want the element to APPEAR
					if match != nil {
						found = true
						break
					}
				}

				time.Sleep(pollInterval)
			}

			seq, _ := session.IncrementSeq(sid)

			if !found {
				return writeJSON(cmd, response.OK{
					"ok":        false,
					"sid":       sid,
					"seq":       seq,
					"found":     false,
					"reason":    "timeout",
					"polls":     polls,
					"timeout_ms": timeoutMs,
				})
			}

			return writeJSON(cmd, response.OK{
				"ok":         true,
				"sid":        sid,
				"seq":        seq,
				"found":      true,
				"polls":      polls,
				"timeout_ms": timeoutMs,
				"elapsed_ms": int(time.Since(deadline.Add(-time.Duration(timeoutMs)*time.Millisecond)).Milliseconds()),
			})
		},
	}

	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	cmd.Flags().StringVar(&text, "text", "", "wait for element containing this text")
	cmd.Flags().StringVar(&ref, "ref", "", "wait for element with this ref")
	cmd.Flags().StringVar(&resourceID, "resource-id", "", "wait for element with this resource-id")
	cmd.Flags().BoolVar(&gone, "gone", false, "wait for element to DISAPPEAR (default: appear)")
	cmd.Flags().IntVar(&timeoutMs, "timeout", 10000, "timeout in milliseconds")
	cmd.Flags().IntVar(&intervalMs, "interval", 500, "poll interval in milliseconds")
	return cmd
}
