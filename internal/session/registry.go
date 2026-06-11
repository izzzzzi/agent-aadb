package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/izzzzzi/agent-aadb/internal/state"
)

type DeviceInfo struct {
	Serial       string `json:"serial"`
	Product      string `json:"product,omitempty"`
	Model        string `json:"model,omitempty"`
	Device       string `json:"device,omitempty"`
	AndroidVer   string `json:"android_version,omitempty"`
	APILevel     int    `json:"api_level,omitempty"`
	Manufacturer string `json:"manufacturer,omitempty"`
	BatteryLevel int    `json:"battery_level,omitempty"`
	ScreenSize   string `json:"screen_size,omitempty"`
	Orientation  string `json:"orientation,omitempty"`
}

type Record struct {
	SID       string     `json:"sid"`
	Name      string     `json:"name"`
	Device    DeviceInfo `json:"device"`
	CreatedAt time.Time  `json:"created_at"`
	Seq       int        `json:"seq"`
	State     string     `json:"state"`
}

func NewRecord(sid, name string, info DeviceInfo) Record {
	return Record{
		SID:       sid,
		Name:      name,
		Device:    info,
		CreatedAt: time.Now().UTC(),
		Seq:       0,
		State:     "active",
	}
}

type registry struct {
	Sessions []Record `json:"sessions"`
}

func Save(r Record) error {
	_ = state.EnsureDirs()
	p := registryPath()
	var reg registry
	data, _ := os.ReadFile(p)
	_ = json.Unmarshal(data, &reg)

	found := false
	for i, s := range reg.Sessions {
		if s.SID == r.SID {
			reg.Sessions[i] = r
			found = true
			break
		}
	}
	if !found {
		reg.Sessions = append(reg.Sessions, r)
	}

	data, err := json.MarshalIndent(reg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o600)
}

func Get(sid string) (Record, bool) {
	reg, err := load()
	if err != nil {
		return Record{}, false
	}
	for _, r := range reg.Sessions {
		if r.SID == sid && r.State == "active" {
			return r, true
		}
	}
	return Record{}, false
}

func List() []Record {
	reg, err := load()
	if err != nil {
		return nil
	}
	sort.Slice(reg.Sessions, func(i, j int) bool {
		return reg.Sessions[i].CreatedAt.After(reg.Sessions[j].CreatedAt)
	})
	return reg.Sessions
}

func UpdateState(sid, state string) error {
	reg, err := load()
	if err != nil {
		return err
	}
	for i, r := range reg.Sessions {
		if r.SID == sid {
			reg.Sessions[i].State = state
			break
		}
	}
	data, err := json.MarshalIndent(reg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(registryPath(), data, 0o600)
}

func IncrementSeq(sid string) (int, error) {
	reg, err := load()
	if err != nil {
		return 0, err
	}
	for i, r := range reg.Sessions {
		if r.SID == sid {
			reg.Sessions[i].Seq++
			seq := reg.Sessions[i].Seq
			data, err := json.MarshalIndent(reg, "", "  ")
			if err != nil {
				return 0, err
			}
			return seq, os.WriteFile(registryPath(), data, 0o600)
		}
	}
	return 0, errors.New("session not found")
}

func Remove(sid string) error {
	reg, err := load()
	if err != nil {
		return err
	}
	filtered := reg.Sessions[:0]
	for _, r := range reg.Sessions {
		if !strings.EqualFold(r.SID, sid) {
			filtered = append(filtered, r)
		}
	}
	reg.Sessions = filtered
	data, err := json.MarshalIndent(reg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(registryPath(), data, 0o600)
}

func load() (*registry, error) {
	p := registryPath()
	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return &registry{}, nil
		}
		return nil, err
	}
	var reg registry
	if err := json.Unmarshal(data, &reg); err != nil {
		return &registry{}, nil
	}
	return &reg, nil
}

func registryPath() string {
	return filepath.Join(state.SessionsDir(), "registry.json")
}

// SaveOutput saves command output for paginated reading.
func SaveOutput(sid string, seq int, stream string, content string) error {
	_ = state.EnsureDirs()
	dir := filepath.Join(state.OutputsDir(), sid)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	ext := "out"
	if stream == "stderr" {
		ext = "err"
	}
	path := filepath.Join(dir, seqFileName(seq, ext))
	return os.WriteFile(path, []byte(content), 0o600)
}

// ReadOutput reads a paginated window of session command output.
func ReadOutput(sid string, seq int, stream string, offset, limit int) (string, int, bool, error) {
	ext := "out"
	if stream == "stderr" {
		ext = "err"
	}
	path := filepath.Join(state.OutputsDir(), sid, seqFileName(seq, ext))
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", 0, false, errors.New("output not found")
		}
		return "", 0, false, err
	}

	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	total := len(lines)
	if offset >= total {
		return "", total, false, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	content := strings.Join(lines[offset:end], "\n")
	hasMore := end < total
	return content, total, hasMore, nil
}

func seqFileName(seq int, ext string) string {
	return fmt.Sprintf("%06d.%s", seq, ext)
}
