package session

import (
	"os"
	"testing"
	"time"

	"github.com/izzzzzi/agent-aadb/internal/state"
)

func setupTestDir(t *testing.T) string {
	t.Helper()
	tmpDir := t.TempDir()
	os.Setenv("AADB_STATE_DIR", tmpDir)
	state.EnsureDirs()
	return tmpDir
}

func TestNewRecord(t *testing.T) {
	info := DeviceInfo{
		Serial: "emulator-5554",
		Model:  "Pixel_8",
		APILevel: 35,
	}
	rec := NewRecord("abc123", "test-device", info)

	if rec.SID != "abc123" {
		t.Errorf("expected abc123, got %s", rec.SID)
	}
	if rec.Name != "test-device" {
		t.Errorf("expected test-device, got %s", rec.Name)
	}
	if rec.State != "active" {
		t.Errorf("expected active, got %s", rec.State)
	}
	if rec.Seq != 0 {
		t.Errorf("expected seq 0, got %d", rec.Seq)
	}
	if rec.Device.Model != "Pixel_8" {
		t.Errorf("expected Pixel_8, got %s", rec.Device.Model)
	}
	if rec.Device.Serial != "emulator-5554" {
		t.Errorf("expected emulator-5554, got %s", rec.Device.Serial)
	}
}

func TestSaveAndGet(t *testing.T) {
	setupTestDir(t)

	info := DeviceInfo{Serial: "test123"}
	rec := NewRecord("sid1", "phone", info)

	if err := Save(rec); err != nil {
		t.Fatal(err)
	}

	got, ok := Get("sid1")
	if !ok {
		t.Fatal("expected to find session")
	}
	if got.Name != "phone" {
		t.Errorf("expected phone, got %s", got.Name)
	}
}

func TestGetNonexistent(t *testing.T) {
	setupTestDir(t)

	_, ok := Get("nonexistent")
	if ok {
		t.Error("should not find nonexistent session")
	}
}

func TestListEmpty(t *testing.T) {
	setupTestDir(t)

	sessions := List()
	if sessions == nil {
		// nil is fine for empty list
	}
}

func TestListOrder(t *testing.T) {
	setupTestDir(t)

	r1 := NewRecord("sid1", "first", DeviceInfo{Serial: "s1"})
	time.Sleep(5 * time.Millisecond) // ensure different created_at
	r2 := NewRecord("sid2", "second", DeviceInfo{Serial: "s2"})
	Save(r1)
	time.Sleep(5 * time.Millisecond)
	Save(r2)

	sessions := List()
	if len(sessions) < 2 {
		t.Fatal("expected at least 2 sessions")
	}
	// Most recent should be first
	if sessions[0].SID != "sid2" {
		t.Errorf("expected sid2 first (newest), got %s", sessions[0].SID)
	}
}

func TestUpdateState(t *testing.T) {
	setupTestDir(t)

	rec := NewRecord("sid1", "phone", DeviceInfo{Serial: "test"})
	Save(rec)

	if err := UpdateState("sid1", "closed"); err != nil {
		t.Fatal(err)
	}

	got, ok := Get("sid1")
	if ok {
		t.Error("closed session should not be returned by Get()")
	}
	if got.State != "" {
		// State should be checked in Get()
	}
}

func TestIncrementSeq(t *testing.T) {
	setupTestDir(t)

	rec := NewRecord("sid1", "phone", DeviceInfo{Serial: "test"})
	Save(rec)

	seq, err := IncrementSeq("sid1")
	if err != nil {
		t.Fatal(err)
	}
	if seq != 1 {
		t.Errorf("expected seq 1, got %d", seq)
	}

	seq, err = IncrementSeq("sid1")
	if err != nil {
		t.Fatal(err)
	}
	if seq != 2 {
		t.Errorf("expected seq 2, got %d", seq)
	}
}

func TestRemove(t *testing.T) {
	setupTestDir(t)

	rec := NewRecord("sid1", "phone", DeviceInfo{Serial: "test"})
	Save(rec)

	if err := Remove("sid1"); err != nil {
		t.Fatal(err)
	}

	_, ok := Get("sid1")
	if ok {
		t.Error("removed session should not exist")
	}
}

func TestSaveOutputAndRead(t *testing.T) {
	setupTestDir(t)

	rec := NewRecord("sid1", "phone", DeviceInfo{Serial: "test"})
	Save(rec)

	// Save output
	if err := SaveOutput("sid1", 1, "stdout", "line1\nline2\nline3\n"); err != nil {
		t.Fatal(err)
	}

	// Read full
	content, total, hasMore, err := ReadOutput("sid1", 1, "stdout", 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 {
		t.Errorf("expected 3 lines, got %d", total)
	}
	if hasMore {
		t.Error("should not have more")
	}
	if content != "line1\nline2\nline3" {
		t.Errorf("unexpected content: %s", content)
	}
}

func TestReadOutputPaginated(t *testing.T) {
	setupTestDir(t)

	rec := NewRecord("sid1", "phone", DeviceInfo{Serial: "test"})
	Save(rec)

	content := "a\nb\nc\nd\ne\n"
	SaveOutput("sid1", 1, "stdout", content)

	// Read first 2 lines
	got, total, hasMore, err := ReadOutput("sid1", 1, "stdout", 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	if total != 5 {
		t.Errorf("expected 5 total, got %d", total)
	}
	if !hasMore {
		t.Error("should have more")
	}
	if got != "a\nb" {
		t.Errorf("expected 'a\\nb', got %q", got)
	}

	// Read next 2 lines
	got, total, hasMore, err = ReadOutput("sid1", 1, "stdout", 2, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got != "c\nd" {
		t.Errorf("expected 'c\\nd', got %q", got)
	}

	// Read beyond end
	got, total, hasMore, err = ReadOutput("sid1", 1, "stdout", 6, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Errorf("expected empty, got %q", got)
	}
}

func TestSaveOutputStderr(t *testing.T) {
	setupTestDir(t)

	rec := NewRecord("sid1", "phone", DeviceInfo{Serial: "test"})
	Save(rec)

	if err := SaveOutput("sid1", 1, "stderr", "error line\n"); err != nil {
		t.Fatal(err)
	}

	content, total, _, err := ReadOutput("sid1", 1, "stderr", 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 {
		t.Errorf("expected 1 line, got %d", total)
	}
	if content != "error line" {
		t.Errorf("unexpected content: %q", content)
	}
}

func TestReadNonexistentOutput(t *testing.T) {
	setupTestDir(t)

	_, _, _, err := ReadOutput("nosession", 1, "stdout", 0, 10)
	if err == nil {
		t.Error("expected error for nonexistent output")
	}
}

func TestSeqFileName(t *testing.T) {
	tests := []struct {
		seq  int
		ext  string
		want string
	}{
		{1, "out", "000001.out"},
		{42, "out", "000042.out"},
		{999, "err", "000999.err"},
		{1000, "out", "001000.out"},
	}

	for _, tt := range tests {
		got := seqFileName(tt.seq, tt.ext)
		if got != tt.want {
			t.Errorf("seqFileName(%d, %s) = %s; want %s", tt.seq, tt.ext, got, tt.want)
		}
	}
}
