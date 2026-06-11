package ids

import (
	"testing"
)

func TestNew(t *testing.T) {
	id, err := New()
	if err != nil {
		t.Fatal(err)
	}

	if len(id) != 8 {
		t.Errorf("expected id length 8, got %d (%s)", len(id), id)
	}

	if !Valid(id) {
		t.Errorf("valid id %s failed Valid()", id)
	}

	if !ValidSessionID(id) {
		t.Errorf("valid id %s failed ValidSessionID()", id)
	}
}

func TestNewUnique(t *testing.T) {
	ids := make(map[string]bool)
	for i := 0; i < 100; i++ {
		id, err := New()
		if err != nil {
			t.Fatal(err)
		}
		if ids[id] {
			t.Errorf("duplicate id generated: %s", id)
		}
		ids[id] = true
	}
}

func TestValidEmpty(t *testing.T) {
	if Valid("") {
		t.Error("empty string should not be valid")
	}
	if ValidSessionID("") {
		t.Error("empty string should not be valid session id")
	}
}

func TestValidInvalidHex(t *testing.T) {
	if Valid("zzzzzzzz") {
		t.Error("non-hex string should not be valid")
	}
	if ValidSessionID("zzzzzzzz") {
		t.Error("non-hex string should not be valid session id")
	}
}

func TestValidShort(t *testing.T) {
	if ValidSessionID("abc") {
		t.Error("short string should not be valid session id")
	}
}

func TestValidLong(t *testing.T) {
	if ValidSessionID("abcdefghij") {
		t.Error("long string should not be valid session id")
	}
}

func TestValidHex(t *testing.T) {
	if !Valid("a1b2c3d4") {
		t.Error("valid hex should pass")
	}
	if !Valid("abcdef0123456789") {
		t.Error("valid hex should pass")
	}
}

func TestValidSessionIDLonger(t *testing.T) {
	// ValidSessionID only accepts exactly 8 chars
	if Valid("abcdef0123456789") != true {
		t.Error("Valid() should accept longer hex strings")
	}
	if ValidSessionID("abcdef0123456789") != false {
		t.Error("ValidSessionID() should reject longer hex strings")
	}
}

func TestNewGeneratesValidIDs(t *testing.T) {
	for i := 0; i < 50; i++ {
		id, err := New()
		if err != nil {
			t.Fatal(err)
		}
		if !Valid(id) || !ValidSessionID(id) {
			t.Errorf("generated id %s should be valid", id)
		}
	}
}
