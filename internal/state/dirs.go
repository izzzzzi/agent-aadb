package state

import (
	"os"
	"path/filepath"
	"runtime"
)

func BaseDir() string {
	if override := os.Getenv("AADB_STATE_DIR"); override != "" {
		return override
	}
	switch runtime.GOOS {
	case "windows":
		if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
			return filepath.Join(localAppData, "aadb")
		}
	case "darwin":
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			return filepath.Join(home, "Library", "Application Support", "aadb")
		}
	default:
		if stateHome := os.Getenv("XDG_STATE_HOME"); stateHome != "" {
			return filepath.Join(stateHome, "aadb")
		}
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			return filepath.Join(home, ".local", "state", "aadb")
		}
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".aadb")
}

func EnsureDirs() error {
	dirs := []string{
		BaseDir(),
		filepath.Join(BaseDir(), "sessions"),
		filepath.Join(BaseDir(), "outputs"),
		filepath.Join(BaseDir(), "audit"),
		filepath.Join(BaseDir(), "profiles"),
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return err
		}
	}
	return nil
}

func SessionsDir() string {
	return filepath.Join(BaseDir(), "sessions")
}

func OutputsDir() string {
	return filepath.Join(BaseDir(), "outputs")
}

func AuditDir() string {
	return filepath.Join(BaseDir(), "audit")
}

func ProfilesDir() string {
	return filepath.Join(BaseDir(), "profiles")
}
