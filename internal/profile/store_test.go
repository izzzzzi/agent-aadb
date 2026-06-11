package profile

import (
	"os"
	"testing"

	"github.com/izzzzzi/agent-aadb/internal/state"
)

func setupTestDir(t *testing.T) string {
	t.Helper()
	tmpDir := t.TempDir()
	os.Setenv("AADB_STATE_DIR", tmpDir)
	state.EnsureDirs()
	return tmpDir
}

func TestSaveAndLoad(t *testing.T) {
	setupTestDir(t)

	p := Profile{
		Name:        "test-profile",
		App:         "com.example.app",
		Device:      "emulator-5554",
		InitScript:  "input keyevent 82",
		Description: "test profile",
		Tags:        []string{"testing", "demo"},
		Screen: &ScreenSettings{
			Orientation: "landscape",
			Brightness:  200,
			StayAwake:   true,
		},
		CreatedAt: "2026-01-01T00:00:00Z",
	}

	if err := Save(p); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load("test-profile")
	if err != nil {
		t.Fatal(err)
	}

	if loaded.Name != "test-profile" {
		t.Errorf("expected 'test-profile', got %s", loaded.Name)
	}
	if loaded.App != "com.example.app" {
		t.Errorf("expected 'com.example.app', got %s", loaded.App)
	}
	if loaded.Device != "emulator-5554" {
		t.Errorf("expected 'emulator-5554', got %s", loaded.Device)
	}
	if len(loaded.Tags) != 2 {
		t.Errorf("expected 2 tags, got %d", len(loaded.Tags))
	}
	if loaded.Screen == nil {
		t.Fatal("expected screen settings")
	}
	if loaded.Screen.Orientation != "landscape" {
		t.Errorf("expected landscape, got %s", loaded.Screen.Orientation)
	}
	if !loaded.Screen.StayAwake {
		t.Error("expected stay awake")
	}
}

func TestList(t *testing.T) {
	setupTestDir(t)

	p1 := Profile{Name: "profile-a", CreatedAt: "2026-01-01T00:00:00Z"}
	p2 := Profile{Name: "profile-b", CreatedAt: "2026-01-02T00:00:00Z"}
	Save(p1)
	Save(p2)

	profiles, err := List()
	if err != nil {
		t.Fatal(err)
	}

	if len(profiles) != 2 {
		t.Errorf("expected 2 profiles, got %d", len(profiles))
	}
}

func TestListEmpty(t *testing.T) {
	setupTestDir(t)

	profiles, err := List()
	if err != nil {
		t.Fatal(err)
	}
	if len(profiles) != 0 {
		t.Errorf("expected 0 profiles, got %d", len(profiles))
	}
}

func TestDelete(t *testing.T) {
	setupTestDir(t)

	p := Profile{Name: "to-delete", CreatedAt: "now"}
	Save(p)

	if err := Delete("to-delete"); err != nil {
		t.Fatal(err)
	}

	_, err := Load("to-delete")
	if err == nil {
		t.Error("expected error loading deleted profile")
	}
}

func TestDeleteNonexistent(t *testing.T) {
	setupTestDir(t)

	if err := Delete("nonexistent"); err != nil {
		t.Errorf("deleting nonexistent should not error: %s", err)
	}
}

func TestLoadNonexistent(t *testing.T) {
	setupTestDir(t)

	_, err := Load("nonexistent")
	if err == nil {
		t.Error("expected error loading nonexistent profile")
	}
}

func TestSaveOverwrite(t *testing.T) {
	setupTestDir(t)

	p1 := Profile{Name: "profile", Description: "v1", CreatedAt: "now"}
	Save(p1)

	p2 := Profile{Name: "profile", Description: "v2", CreatedAt: "later"}
	Save(p2)

	loaded, err := Load("profile")
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Description != "v2" {
		t.Errorf("expected 'v2', got %s", loaded.Description)
	}
}

func TestProfileApplyScreenOrientation(t *testing.T) {
	p := Profile{
		Name: "test",
		Screen: &ScreenSettings{
			Orientation: "landscape",
		},
	}

	var cmds []string
	runner := func(cmd string) (string, error) {
		cmds = append(cmds, cmd)
		return "", nil
	}

	_ = p.Apply("serial", runner)

	found := false
	for _, c := range cmds {
		if c == "settings put system user_rotation 1" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected screen orientation command")
	}
}

func TestProfileApplyInitScript(t *testing.T) {
	p := Profile{
		Name:       "test",
		InitScript: "input keyevent 82\ninput keyevent 4\n# comment\n\ninput tap 100 200",
	}

	var cmds []string
	runner := func(cmd string) (string, error) {
		cmds = append(cmds, cmd)
		return "", nil
	}

	_ = p.Apply("serial", runner)

	if len(cmds) != 3 {
		t.Errorf("expected 3 commands (skipping empty/comment), got %d", len(cmds))
	}
}

func TestProfileApplyAppLaunch(t *testing.T) {
	p := Profile{
		Name: "test",
		App:  "com.example.app",
	}

	var cmds []string
	runner := func(cmd string) (string, error) {
		cmds = append(cmds, cmd)
		return "", nil
	}

	_ = p.Apply("serial", runner)

	if len(cmds) != 1 {
		t.Errorf("expected 1 command (app launch), got %d", len(cmds))
	}
	if cmds[0] != "am start -n com.example.app" {
		t.Errorf("expected app launch intent, got %s", cmds[0])
	}
}

func TestProfileApplyAppWithActivity(t *testing.T) {
	p := Profile{
		Name:     "test",
		App:      "com.example.app",
		Activity: ".MainActivity",
	}

	var cmds []string
	runner := func(cmd string) (string, error) {
		cmds = append(cmds, cmd)
		return "", nil
	}

	_ = p.Apply("serial", runner)

	if cmds[0] != "am start -n com.example.app/.MainActivity" {
		t.Errorf("unexpected: %s", cmds[0])
	}
}

func TestRotationCode(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"portrait", "0"},
		{"0", "0"},
		{"landscape", "1"},
		{"1", "1"},
		{"portrait_reverse", "2"},
		{"landscape_reverse", "3"},
		{"unknown", "0"},
	}
	for _, tt := range tests {
		got := rotationCode(tt.input)
		if got != tt.want {
			t.Errorf("rotationCode(%q) = %q; want %q", tt.input, got, tt.want)
		}
	}
}
