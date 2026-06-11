package response

import (
	"encoding/json"
	"testing"
)

func TestMarshal(t *testing.T) {
	data := OK{"hello": "world"}
	body, err := Marshal(data)
	if err != nil {
		t.Fatal(err)
	}

	var result map[string]any
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatal(err)
	}

	if result["hello"] != "world" {
		t.Errorf("expected 'world', got %v", result["hello"])
	}

	// Must end with newline
	if len(body) > 0 && body[len(body)-1] != '\n' {
		t.Error("marshal output must end with newline")
	}
}

func TestMarshalSuccess(t *testing.T) {
	data := map[string]any{"foo": "bar"}
	body, err := MarshalSuccess(data)
	if err != nil {
		t.Fatal(err)
	}

	var result map[string]any
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatal(err)
	}

	if result["ok"] != true {
		t.Error("ok must be true")
	}
	if result["foo"] != "bar" {
		t.Errorf("expected 'bar', got %v", result["foo"])
	}
}

func TestMarshalSuccessNil(t *testing.T) {
	body, err := MarshalSuccess(nil)
	if err != nil {
		t.Fatal(err)
	}

	var result map[string]any
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatal(err)
	}

	if result["ok"] != true {
		t.Error("ok must be true")
	}
}

func TestMarshalError(t *testing.T) {
	body, err := MarshalError("test_error", "something broke", "try again")
	if err != nil {
		t.Fatal(err)
	}

	var result Error
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatal(err)
	}

	if result.OK != false {
		t.Error("ok must be false for errors")
	}
	if result.Code != "test_error" {
		t.Errorf("expected test_error, got %s", result.Code)
	}
	if result.Message != "something broke" {
		t.Errorf("expected 'something broke', got %s", result.Message)
	}
	if result.Hint != "try again" {
		t.Errorf("expected 'try again', got %s", result.Hint)
	}
}

func TestMarshalErrorEmptyHint(t *testing.T) {
	body, err := MarshalError("code", "msg", "")
	if err != nil {
		t.Fatal(err)
	}

	var result Error
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatal(err)
	}

	if result.OK != false {
		t.Error("ok must be false")
	}
}

func TestMarshalErrorNewline(t *testing.T) {
	body, err := MarshalError("err", "msg", "hint")
	if err != nil {
		t.Fatal(err)
	}
	if len(body) == 0 || body[len(body)-1] != '\n' {
		t.Error("marshal output must end with newline")
	}
}

func TestOKMapBehavior(t *testing.T) {
	// OK is a map, should work with standard Marshal
	resp := OK{
		"ok":   true,
		"sid":  "abc123",
		"name": "test",
	}
	body, err := Marshal(resp)
	if err != nil {
		t.Fatal(err)
	}

	var parsed map[string]any
	if err := json.Unmarshal(body, &parsed); err != nil {
		t.Fatal(err)
	}

	if parsed["sid"] != "abc123" {
		t.Errorf("expected abc123, got %v", parsed["sid"])
	}
}
