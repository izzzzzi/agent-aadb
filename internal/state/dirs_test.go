package state

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBaseDirDefault(t *testing.T) {
	// Unset override env to test default
	os.Unsetenv("AADB_STATE_DIR")
	dir := BaseDir()
	if dir == "" {
		t.Error("BaseDir() should not return empty")
	}
}

func TestBaseDirOverride(t *testing.T) {
	expected := "/tmp/aadb-test"
	os.Setenv("AADB_STATE_DIR", expected)
	defer os.Unsetenv("AADB_STATE_DIR")

	dir := BaseDir()
	if dir != expected {
		t.Errorf("expected %s, got %s", expected, dir)
	}
}

func TestEnsureDirs(t *testing.T) {
	tmpDir := t.TempDir()
	os.Setenv("AADB_STATE_DIR", tmpDir)
	defer os.Unsetenv("AADB_STATE_DIR")

	if err := EnsureDirs(); err != nil {
		t.Fatal(err)
	}

	// Check all dirs exist
	dirs := []string{
		BaseDir(),
		filepath.Join(BaseDir(), "sessions"),
		filepath.Join(BaseDir(), "outputs"),
		filepath.Join(BaseDir(), "audit"),
		filepath.Join(BaseDir(), "profiles"),
	}

	for _, d := range dirs {
		if _, err := os.Stat(d); os.IsNotExist(err) {
			t.Errorf("directory %s should exist", d)
		}
	}
}

func TestEnsureDirsIdempotent(t *testing.T) {
	tmpDir := t.TempDir()
	os.Setenv("AADB_STATE_DIR", tmpDir)
	defer os.Unsetenv("AADB_STATE_DIR")

	// Run twice — should not error
	if err := EnsureDirs(); err != nil {
		t.Fatal(err)
	}
	if err := EnsureDirs(); err != nil {
		t.Fatal(err)
	}
}

func TestSubDirs(t *testing.T) {
	tmpDir := t.TempDir()
	os.Setenv("AADB_STATE_DIR", tmpDir)
	defer os.Unsetenv("AADB_STATE_DIR")

	if err := EnsureDirs(); err != nil {
		t.Fatal(err)
	}

	if !strings.HasSuffix(SessionsDir(), "/sessions") {
		t.Errorf("unexpected SessionsDir: %s", SessionsDir())
	}
	if !strings.HasSuffix(OutputsDir(), "/outputs") {
		t.Errorf("unexpected OutputsDir: %s", OutputsDir())
	}
	if !strings.HasSuffix(AuditDir(), "/audit") {
		t.Errorf("unexpected AuditDir: %s", AuditDir())
	}
	if !strings.HasSuffix(ProfilesDir(), "/profiles") {
		t.Errorf("unexpected ProfilesDir: %s", ProfilesDir())
	}
}

func TestBaseDirPermissions(t *testing.T) {
	tmpDir := t.TempDir()
	// Create a subdirectory with explicit 0700 to test MkdirAll respects mode
	testDir := filepath.Join(tmpDir, "test-perms")
	os.Setenv("AADB_STATE_DIR", testDir)
	defer os.Unsetenv("AADB_STATE_DIR")

	if err := EnsureDirs(); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(testDir)
	if err != nil {
		t.Fatal(err)
	}

	// Should not have group/other write
	if info.Mode().Perm()&0o002 != 0 {
		t.Errorf("base dir should not be world-writable, got %v", info.Mode().Perm())
	}
}
