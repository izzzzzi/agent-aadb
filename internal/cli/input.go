package cli

import (
	"fmt"
	"strings"

	"github.com/izzzzzi/agent-aadb/internal/device"
	"github.com/izzzzzi/agent-aadb/internal/response"
	"github.com/izzzzzi/agent-aadb/internal/session"
	"github.com/izzzzzi/agent-aadb/internal/ui"
	"github.com/spf13/cobra"
)

func newTypeCommand() *cobra.Command {
	var sid string
	var ref string
	var text string

	cmd := &cobra.Command{
		Use:   "type",
		Short: "Type text into a field",
		Example: `  aadb type -s SID --text "hello world"
  aadb type -s SID --ref @i1 --text "user@example.com"`,
		Args: noPositionalArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}
			if text == "" {
				return writeError(cmd, "invalid_args", "--text is required", "")
			}

			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found",
					fmt.Sprintf("session %s not found", sid), "")
			}

			// If ref is specified, tap on the field first
			if ref != "" {
				uiXML, err := device.DumpUIHierarchyToFile(rec.Device.Serial)
				if err != nil {
					return writeError(cmd, "ui_error", err.Error(), "")
				}
				snapshot, parseErr := ui.ParseUIXML(uiXML)
				if parseErr != nil {
					return writeError(cmd, "parse_error", parseErr.Error(), "")
				}
				elem := snapshot.FindElementByRef(ref)
				if elem == nil {
					return writeError(cmd, "element_not_found",
						fmt.Sprintf("ref %s not found", ref), "")
				}
				x, y := elem.Center()
				if _, err := device.Tap(rec.Device.Serial, x, y); err != nil {
					return writeError(cmd, "input_error", err.Error(), "")
				}
			}

			result, err := device.InputText(rec.Device.Serial, text)
			if err != nil {
				return writeError(cmd, "input_error", err.Error(), "")
			}

			seq, _ := session.IncrementSeq(sid)
			_ = session.SaveOutput(sid, seq, "stdout", result)

			return writeJSON(cmd, response.OK{
				"ok":      true,
				"sid":     sid,
				"seq":     seq,
				"text":    text,
				"length":  len(text),
				"ref":     ref,
			})
		},
	}

	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	cmd.Flags().StringVar(&ref, "ref", "", "tap input field by ref first")
	cmd.Flags().StringVar(&text, "text", "", "text to type")
	return cmd
}

func newKeyCommand() *cobra.Command {
	var sid string
	var key string

	cmd := &cobra.Command{
		Use:   "key",
		Short: "Send a key event",
		Long:  `Send a key event. Supported keys: HOME, BACK, ENTER, DEL, TAB, MENU, SEARCH, VOLUME_UP, VOLUME_DOWN, POWER, CAMERA, UP, DOWN, LEFT, RIGHT, DPAD_CENTER, APP_SWITCH, 0-9.`,
		Example: `  aadb key -s SID HOME
  aadb key -s SID BACK
  aadb key -s SID ENTER`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}
			if key == "" && len(args) > 0 {
				key = args[0]
			}
			if key == "" {
				return writeError(cmd, "invalid_args", "key name required", "HOME, BACK, ENTER, etc.")
			}

			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found",
					fmt.Sprintf("session %s not found", sid), "")
			}

			keyCode, found := resolveAndroidKey(strings.ToUpper(key))
			if !found {
				return writeError(cmd, "invalid_args",
					fmt.Sprintf("unknown key: %s", key),
					"supported: HOME, BACK, ENTER, DEL, TAB, VOLUME_UP, VOLUME_DOWN, POWER, 0-9")
			}

			result, err := device.KeyEvent(rec.Device.Serial, keyCode)
			if err != nil {
				return writeError(cmd, "input_error", err.Error(), "")
			}

			seq, _ := session.IncrementSeq(sid)
			_ = session.SaveOutput(sid, seq, "stdout", result)

			return writeJSON(cmd, response.OK{
				"ok":       true,
				"sid":      sid,
				"seq":      seq,
				"key":      key,
				"key_code": keyCode,
			})
		},
	}

	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	cmd.Flags().StringVar(&key, "key", "", "key name (HOME, BACK, ENTER, ...)")
	return cmd
}

// resolveAndroidKey maps key names to Android keycodes.
func resolveAndroidKey(name string) (int, bool) {
	switch name {
	case "HOME":
		return 3, true
	case "BACK":
		return 4, true
	case "CALL":
		return 5, true
	case "ENDCALL":
		return 6, true
	case "ENTER":
		return 66, true
	case "DEL", "DELETE":
		return 67, true
	case "TAB":
		return 61, true
	case "SPACE":
		return 62, true
	case "MENU":
		return 82, true
	case "SEARCH":
		return 84, true
	case "VOLUME_UP":
		return 24, true
	case "VOLUME_DOWN":
		return 25, true
	case "POWER":
		return 26, true
	case "CAMERA":
		return 27, true
	case "CLEAR":
		return 28, true
	case "UP":
		return 19, true
	case "DOWN":
		return 20, true
	case "LEFT":
		return 21, true
	case "RIGHT":
		return 22, true
	case "DPAD_CENTER":
		return 23, true
	case "APP_SWITCH":
		return 187, true
	case "0":
		return 7, true
	case "1":
		return 8, true
	case "2":
		return 9, true
	case "3":
		return 10, true
	case "4":
		return 11, true
	case "5":
		return 12, true
	case "6":
		return 13, true
	case "7":
		return 14, true
	case "8":
		return 15, true
	case "9":
		return 16, true
	default:
		return 0, false
	}
}

func newSwipeCommand() *cobra.Command {
	var sid string
	var x1, y1, x2, y2 int
	var duration int

	cmd := &cobra.Command{
		Use:   "swipe",
		Short: "Swipe between two points",
		Example: `  aadb swipe -s SID 100 200 300 400
  aadb swipe -s SID 100 200 300 400 --duration 500`,
		Args: cobra.ExactArgs(4),
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}
			fmt.Sscanf(args[0], "%d", &x1)
			fmt.Sscanf(args[1], "%d", &y1)
			fmt.Sscanf(args[2], "%d", &x2)
			fmt.Sscanf(args[3], "%d", &y2)

			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found",
					fmt.Sprintf("session %s not found", sid), "")
			}

			result, err := device.Swipe(rec.Device.Serial, x1, y1, x2, y2, duration)
			if err != nil {
				return writeError(cmd, "input_error", err.Error(), "")
			}

			seq, _ := session.IncrementSeq(sid)
			_ = session.SaveOutput(sid, seq, "stdout", result)

			return writeJSON(cmd, response.OK{
				"ok":       true,
				"sid":      sid,
				"seq":      seq,
				"x1":       x1,
				"y1":       y1,
				"x2":       x2,
				"y2":       y2,
				"duration": duration,
			})
		},
	}

	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	cmd.Flags().IntVar(&duration, "duration", 300, "swipe duration in ms")
	return cmd
}

func newScrollCommand() *cobra.Command {
	var sid string
	var direction string
	var pages int
	var distance int
	var ref string

	cmd := &cobra.Command{
		Use:   "scroll",
		Short: "Smart scroll",
		Example: `  aadb scroll -s SID down
  aadb scroll -s SID down --pages 3
  aadb scroll -s SID up --distance 500`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if sid == "" {
				return writeError(cmd, "invalid_args", "--sid is required", "")
			}
			if direction == "" && len(args) > 0 {
				direction = args[0]
			}
			direction = strings.ToLower(direction)
			if direction != "up" && direction != "down" && direction != "left" && direction != "right" {
				return writeError(cmd, "invalid_args",
					fmt.Sprintf("invalid direction: %s", direction),
					"use up, down, left, or right")
			}

			rec, ok := session.Get(sid)
			if !ok {
				return writeError(cmd, "session_not_found",
					fmt.Sprintf("session %s not found", sid), "")
			}

			// Get screen size
			w, h, err := device.GetScreenSize(rec.Device.Serial)
			if err != nil {
				return writeError(cmd, "device_error", err.Error(), "")
			}

			// Calculate scroll coordinates
			if distance <= 0 {
				distance = h / 3 // Default: scroll 1/3 of screen
			}
			if pages > 0 {
				distance = distance * pages
			}

			var x1, y1, x2, y2 int
			switch direction {
			case "down":
				x1, y1 = w/2, h*3/4
				x2, y2 = w/2, h*3/4-distance
			case "up":
				x1, y1 = w/2, h/4
				x2, y2 = w/2, h/4+distance
			case "left":
				x1, y1 = w*3/4, h/2
				x2, y2 = w*3/4-distance, h/2
			case "right":
				x1, y1 = w/4, h/2
				x2, y2 = w/4+distance, h/2
			}

			result, err := device.Swipe(rec.Device.Serial, x1, y1, x2, y2, 200)
			if err != nil {
				return writeError(cmd, "input_error", err.Error(), "")
			}

			seq, _ := session.IncrementSeq(sid)
			_ = session.SaveOutput(sid, seq, "stdout", result)

			return writeJSON(cmd, response.OK{
				"ok":        true,
				"sid":       sid,
				"seq":       seq,
				"direction": direction,
				"distance":  distance,
				"pages":     pages,
				"from":      fmt.Sprintf("(%d,%d)", x1, y1),
				"to":        fmt.Sprintf("(%d,%d)", x2, y2),
			})
		},
	}

	cmd.Flags().StringVarP(&sid, "sid", "s", "", "session id")
	cmd.Flags().StringVar(&direction, "direction", "", "scroll direction (up/down/left/right)")
	cmd.Flags().IntVar(&pages, "pages", 1, "number of pages to scroll")
	cmd.Flags().IntVar(&distance, "distance", 0, "scroll distance in px (default: 1/3 screen)")
	cmd.Flags().StringVar(&ref, "ref", "", "scroll within element (not yet implemented)")
	return cmd
}
