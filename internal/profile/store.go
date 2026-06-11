package profile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/izzzzzi/agent-aadb/internal/state"
)

type Profile struct {
	Name       string `json:"name"`
	Device     string `json:"device,omitempty"`
	InitScript string `json:"init_script,omitempty"`
	CreatedAt  string `json:"created_at"`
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
