package cli

import (
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/izzzzzi/agent-aadb/internal/device"
	"github.com/izzzzzi/agent-aadb/internal/response"
	"github.com/izzzzzi/agent-aadb/internal/session"
	"github.com/izzzzzi/agent-aadb/internal/ui"
	"github.com/spf13/cobra"
)

func newObserveCommand() *cobra.Command {
	var sid string
	var width int
	var full bool
	var raw bool

	cmd := &cobra.Command{
		Use:   "observe",
		Short: "Capture screenshot and UI element tree",
		Long:  `Takes a screenshot and parses the UI hierarchy, returning refs (@e1, @i1) for interaction.`,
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

			// Capture screenshot
			screenshotData, err := device.TakeScreenshot(rec.Device.Serial)
			if err != nil {
				screenshotData = nil
			}

			// Dump UI hierarchy
			uiXML, err := device.DumpUIHierarchyToFile(rec.Device.Serial)
			if err != nil {
				return writeError(cmd, "ui_error",
					fmt.Sprintf("failed to get UI hierarchy: %s", err),
					"ensure screen is on and device is unlocked")
			}

			if raw {
				_, _ = cmd.OutOrStdout().Write([]byte(uiXML))
				return nil
			}

			// Parse UI XML
			snapshot, err := ui.ParseUIXML(uiXML)
			if err != nil {
				return writeError(cmd, "parse_error",
					fmt.Sprintf("failed to parse UI: %s", err), "")
			}

			// Encode screenshot
			var screenshotB64 string
			if screenshotData != nil {
				screenshotB64 = base64.StdEncoding.EncodeToString(screenshotData)
				if width > 0 && width < 1080 {
					// Add a note about resize; actual resizing would need image processing
				}
			}

			// Get context
			ctx := snapshot.Context
			ctx["serial"] = rec.Device.Serial
			if rec.Device.Model != "" {
				ctx["model"] = rec.Device.Model
			}
			if rec.Device.ScreenSize != "" {
				ctx["screen_size"] = rec.Device.ScreenSize
			}

			resp := response.OK{
				"ok":        true,
				"sid":       sid,
				"session":   rec.Name,
				"elements":  snapshot.Elements,
				"inputs":    snapshot.Inputs,
				"context":   ctx,
			}

			if screenshotB64 != "" {
				resp["screenshot"] = screenshotB64
			}

			if !full {
				// Compact mode: show only first N elements and inputs
				elements := snapshot.Elements
				inputs := snapshot.Inputs
				if len(elements) > 50 {
					elements = elements[:50]
					resp["elements_truncated"] = true
				}
				if len(inputs) > 20 {
					inputs = inputs[:20]
					resp["inputs_truncated"] = true
				}
				resp["elements"] = elements
				resp["inputs"] = inputs
			}

			return writeJSON(cmd, resp)
		},
	}

	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	cmd.Flags().IntVar(&width, "width", 540, "screenshot width (for token economy)")
	cmd.Flags().BoolVar(&full, "full", false, "show full UI tree without truncation")
	cmd.Flags().BoolVar(&raw, "raw", false, "print raw UI XML instead of parsed output")
	return cmd
}

func newTapCommand() *cobra.Command {
	var sid string
	var ref string
	var text string
	var long bool
	var duration int

	cmd := &cobra.Command{
		Use:   "tap",
		Short: "Tap an element or coordinates",
		Example: `  aadb tap -s SID --ref @e1
  aadb tap -s SID --text "Submit"
  aadb tap -s SID 540 960
  aadb tap -s SID --ref @e1 --long`,
		Args: cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}

			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found",
					fmt.Sprintf("session %s not found", sid), "")
			}

			var x, y int
			var err error

			if ref != "" {
				// Need to get UI tree to find element
				uiXML, uiErr := device.DumpUIHierarchyToFile(rec.Device.Serial)
				if uiErr != nil {
					return writeError(cmd, "ui_error", uiErr.Error(), "")
				}
				snapshot, parseErr := ui.ParseUIXML(uiXML)
				if parseErr != nil {
					return writeError(cmd, "parse_error", parseErr.Error(), "")
				}
				elem := snapshot.FindElementByRef(ref)
				if elem == nil {
					return writeError(cmd, "element_not_found",
						fmt.Sprintf("ref %s not found. Take a fresh snapshot first", ref), "")
				}
				x, y = elem.Center()
			} else if text != "" {
				uiXML, uiErr := device.DumpUIHierarchyToFile(rec.Device.Serial)
				if uiErr != nil {
					return writeError(cmd, "ui_error", uiErr.Error(), "")
				}
				snapshot, parseErr := ui.ParseUIXML(uiXML)
				if parseErr != nil {
					return writeError(cmd, "parse_error", parseErr.Error(), "")
				}
				elem := snapshot.FindElementByText(text)
				if elem == nil {
					// Show available texts for actionable error
					var visible []string
					for _, e := range snapshot.Elements {
						if e.Text != "" {
							visible = append(visible, fmt.Sprintf("%q", e.Text))
						}
					}
					for _, e := range snapshot.Inputs {
						if e.Text != "" {
							visible = append(visible, fmt.Sprintf("%q", e.Text))
						}
					}
					hint := "take a fresh snapshot"
					if len(visible) > 0 {
						hint = fmt.Sprintf("visible elements: %s", strings.Join(visible, ", "))
					}
					return writeError(cmd, "element_not_found",
						fmt.Sprintf("element %q not found", text), hint)
				}
				x, y = elem.Center()
			} else if len(args) >= 2 {
				fmt.Sscanf(args[0], "%d", &x)
				fmt.Sscanf(args[1], "%d", &y)
			} else {
				return writeError(cmd, "invalid_args",
					"specify --ref, --text, or coordinates",
					"use --ref @e1, --text \"Button\", or \"x y\"")
			}

			var result string
			if long {
				if duration <= 0 {
					duration = 500
				}
				result, err = device.LongPress(rec.Device.Serial, x, y, duration)
			} else {
				result, err = device.Tap(rec.Device.Serial, x, y)
			}

			if err != nil {
				return writeError(cmd, "input_error", err.Error(), "")
			}

			// Increment session sequence
			seq, _ := session.IncrementSeq(sid)
			_ = session.SaveOutput(sid, seq, "stdout", result)

			return writeJSON(cmd, response.OK{
				"ok":       true,
				"sid":      sid,
				"seq":      seq,
				"x":        x,
				"y":        y,
				"long":     long,
				"location": fmt.Sprintf("(%d, %d)", x, y),
			})
		},
	}

	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	cmd.Flags().StringVar(&ref, "ref", "", "element ref from snapshot (e.g., @e1)")
	cmd.Flags().StringVar(&text, "text", "", "tap element by text content")
	cmd.Flags().BoolVar(&long, "long", false, "long press")
	cmd.Flags().IntVar(&duration, "duration", 500, "long press duration in ms")
	return cmd
}
