package profile

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/izzzzzi/agent-aadb/internal/state"
)

// ScreenSettings stores screen configuration applied on profile connect.
type ScreenSettings struct {
	Orientation string `json:"orientation,omitempty"` // portrait, landscape
	Brightness  int    `json:"brightness,omitempty"`  // 0-255, 0 = system default
	StayAwake   bool   `json:"stay_awake,omitempty"`  // enable stay awake (developer setting)
	AutoRotate  bool   `json:"auto_rotate,omitempty"` // enable auto-rotate
}

// Profile represents a named device configuration.
type Profile struct {
	Name          string         `json:"name"`
	Device        string         `json:"device,omitempty"`          // serial to auto-connect
	App           string         `json:"app,omitempty"`             // package to auto-launch on connect
	Activity      string         `json:"activity,omitempty"`        // specific activity to launch
	InitScript    string         `json:"init_script,omitempty"`     // shell commands to run on connect
	Screen        *ScreenSettings `json:"screen,omitempty"`         // screen settings applied on connect
	Tags          []string       `json:"tags,omitempty"`            // categorization tags
	Description   string         `json:"description,omitempty"`     // human-readable description
	CreatedAt     string         `json:"created_at"`
	UpdatedAt     string         `json:"updated_at,omitempty"`
}

func List() ([]Profile, error) {
	dir := state.ProfilesDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var profiles []Profile
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			p, err := Load(strings.TrimSuffix(e.Name(), ".json"))
			if err == nil {
				profiles = append(profiles, p)
			}
		}
	}
	return profiles, nil
}

func Load(name string) (Profile, error) {
	path := filepath.Join(state.ProfilesDir(), name+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		return Profile{}, err
	}
	var p Profile
	if err := json.Unmarshal(data, &p); err != nil {
		return Profile{}, err
	}
	return p, nil
}

func Save(p Profile) error {
	if err := os.MkdirAll(state.ProfilesDir(), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(state.ProfilesDir(), p.Name+".json")
	return os.WriteFile(path, data, 0o600)
}

func Delete(name string) error {
	path := filepath.Join(state.ProfilesDir(), name+".json")
	err := os.Remove(path)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// Apply connects with this profile: runs init script, launches app, applies screen settings.
// Returns a map of action → result strings.
func (p *Profile) Apply(serial string, runner func(string) (string, error)) map[string]string {
	results := make(map[string]string)

	// 1. Apply screen settings
	if p.Screen != nil {
		if p.Screen.Orientation != "" {
			key := fmt.Sprintf("settings put system user_rotation %s", rotationCode(p.Screen.Orientation))
			out, err := runner(key)
			if err != nil {
				results["screen_orientation"] = fmt.Sprintf("error: %s", err)
			} else {
				results["screen_orientation"] = out
			}
		}
		if p.Screen.Brightness > 0 {
			out, err := runner(fmt.Sprintf("settings put system screen_brightness %d", p.Screen.Brightness))
			if err != nil {
				results["screen_brightness"] = fmt.Sprintf("error: %s", err)
			} else {
				results["screen_brightness"] = out
			}
		}
		if p.Screen.StayAwake {
			out, err := runner("settings put global stay_on_while_plugged_in 3")
			if err != nil {
				results["stay_awake"] = fmt.Sprintf("error: %s", err)
			} else {
				results["stay_awake"] = out
			}
		}
		if !p.Screen.AutoRotate {
			out, err := runner("settings put system accelerometer_rotation 0")
			if err != nil {
				results["auto_rotate"] = fmt.Sprintf("error: %s", err)
			} else {
				results["auto_rotate"] = out
			}
		}
	}

	// 2. Run init script
	if p.InitScript != "" {
		for _, line := range strings.Split(p.InitScript, "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			out, err := runner(line)
			key := fmt.Sprintf("init_%d", len(results))
			if err != nil {
				results[key] = fmt.Sprintf("error: %s", err)
			} else {
				results[key] = out
			}
		}
	}

	// 3. Launch app
	if p.App != "" {
		intent := p.App
		if p.Activity != "" {
			intent = p.App + "/" + p.Activity
		}
		out, err := runner(fmt.Sprintf("am start -n %s", intent))
		if err != nil {
			results["app_launch"] = fmt.Sprintf("error: %s", err)
		} else {
			results["app_launch"] = out
		}
	}

	return results
}

func rotationCode(orientation string) string {
	switch orientation {
	case "portrait", "0":
		return "0"
	case "landscape", "1":
		return "1"
	case "portrait_reverse", "2":
		return "2"
	case "landscape_reverse", "3":
		return "3"
	default:
		return "0"
	}
}
