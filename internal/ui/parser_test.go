package ui

import (
	"fmt"
	"strings"
	"testing"
)

const testUIXML = `<?xml version="1.0" encoding="UTF-8"?>
<hierarchy rotation="0">
  <node index="0" text="" resource-id="" class="android.widget.FrameLayout" package="com.example" content-desc="" checkable="false" checked="false" clickable="false" enabled="true" focusable="false" focused="false" scrollable="false" long-clickable="false" password="false" selected="false" visible-to-user="true" bounds="[0,0][1080,1920]">
    <node index="0" text="" resource-id="" class="android.widget.LinearLayout" package="com.example" content-desc="" checkable="false" checked="false" clickable="false" enabled="true" focusable="false" focused="false" scrollable="false" long-clickable="false" password="false" selected="false" visible-to-user="true" bounds="[0,0][1080,1920]">
      <node index="0" text="Sign In" resource-id="com.example:id/btn_signin" class="android.widget.Button" package="com.example" content-desc="" checkable="false" checked="false" clickable="true" enabled="true" focusable="true" focused="false" scrollable="false" long-clickable="false" password="false" selected="false" visible-to-user="true" bounds="[340,800][740,920]"/>
      <node index="1" text="" resource-id="com.example:id/input_email" class="android.widget.EditText" package="com.example" content-desc="Email input" checkable="false" checked="false" clickable="true" enabled="true" focusable="true" focused="false" scrollable="false" long-clickable="false" password="false" selected="false" visible-to-user="true" bounds="[100,500][980,600]"/>
      <node index="2" text="Welcome back" resource-id="" class="android.widget.TextView" package="com.example" content-desc="" checkable="false" checked="false" clickable="false" enabled="true" focusable="false" focused="false" scrollable="false" long-clickable="false" password="false" selected="false" visible-to-user="true" bounds="[100,200][980,300]"/>
    </node>
  </node>
</hierarchy>`

func TestParseUIXML(t *testing.T) {
	snapshot, err := ParseUIXML(testUIXML)
	if err != nil {
		t.Fatal(err)
	}

	if snapshot == nil {
		t.Fatal("snapshot should not be nil")
	}
}

func TestParseUIXMLHasElements(t *testing.T) {
	snapshot, err := ParseUIXML(testUIXML)
	if err != nil {
		t.Fatal(err)
	}

	// Should have at least the button and text view
	if len(snapshot.Elements) == 0 {
		t.Error("expected at least 1 element (button)")
	}

	// Should have the edit text as input
	if len(snapshot.Inputs) == 0 {
		t.Error("expected at least 1 input (edit text)")
	}
}

func TestParseUIXMLButtonRef(t *testing.T) {
	snapshot, err := ParseUIXML(testUIXML)
	if err != nil {
		t.Fatal(err)
	}

	elem := snapshot.FindElementByText("Sign In")
	if elem == nil {
		t.Fatal("expected to find 'Sign In' button")
	}

	if elem.Type != "button" {
		t.Errorf("expected type 'button', got %s", elem.Type)
	}
	if !elem.Clickable {
		t.Error("button should be clickable")
	}
	if elem.Ref == "" {
		t.Error("button should have a ref")
	}
}

func TestParseUIXMLInputRef(t *testing.T) {
	snapshot, err := ParseUIXML(testUIXML)
	if err != nil {
		t.Fatal(err)
	}

	elem := snapshot.FindElementByText("Email input")
	if elem == nil {
		// Try finding by content-desc
		for _, in := range snapshot.Inputs {
			if in.ContentDesc == "Email input" {
				elem = &in
				break
			}
		}
	}
	if elem == nil {
		t.Fatal("expected to find email input")
	}
	if elem.Type != "edittext" {
		t.Errorf("expected type 'edittext', got %s", elem.Type)
	}
}

func TestParseUIXMLBounds(t *testing.T) {
	snapshot, err := ParseUIXML(testUIXML)
	if err != nil {
		t.Fatal(err)
	}

	elem := snapshot.FindElementByText("Sign In")
	if elem == nil {
		t.Fatal("expected to find 'Sign In' button")
	}

	if len(elem.Bounds) != 4 {
		t.Fatalf("expected 4 bounds values, got %d", len(elem.Bounds))
	}
	if elem.Bounds[0] != 340 {
		t.Errorf("expected x1=340, got %d", elem.Bounds[0])
	}
	if elem.Bounds[2] != 740 {
		t.Errorf("expected x2=740, got %d", elem.Bounds[2])
	}
}

func TestParseUIXMLCenter(t *testing.T) {
	elem := Element{
		Bounds: []int{100, 200, 300, 400},
	}
	cx, cy := elem.Center()
	if cx != 200 {
		t.Errorf("expected cx=200, got %d", cx)
	}
	if cy != 300 {
		t.Errorf("expected cy=300, got %d", cy)
	}
}

func TestParseUIXMLEmpty(t *testing.T) {
	_, err := ParseUIXML("")
	if err == nil {
		t.Error("expected error for empty input")
	}
}

func TestParseUIXMLNoNode(t *testing.T) {
	_, err := ParseUIXML("<hierarchy></hierarchy>")
	if err == nil {
		t.Error("expected error for XML without node")
	}
}

func TestParseUIXMLContext(t *testing.T) {
	snapshot, err := ParseUIXML(testUIXML)
	if err != nil {
		t.Fatal(err)
	}

	if snapshot.Context["package"] != "com.example" {
		t.Errorf("expected package 'com.example', got %s", snapshot.Context["package"])
	}
}

func TestFindElementByResourceID(t *testing.T) {
	snapshot, err := ParseUIXML(testUIXML)
	if err != nil {
		t.Fatal(err)
	}

	elem := snapshot.FindElementByResourceID("com.example:id/btn_signin")
	if elem == nil {
		t.Fatal("expected to find element by resource-id")
	}
	if elem.Text != "Sign In" {
		t.Errorf("expected 'Sign In', got %s", elem.Text)
	}
}

func TestFindElementByRef(t *testing.T) {
	snapshot, err := ParseUIXML(testUIXML)
	if err != nil {
		t.Fatal(err)
	}

	if len(snapshot.Elements) > 0 {
		ref := snapshot.Elements[0].Ref
		if ref == "" {
			t.Error("element should have a ref")
		}
		elem := snapshot.FindElementByRef(ref)
		if elem == nil {
			t.Errorf("expected to find element by ref %s", ref)
		}
	}
}

func TestParseBoundsInvalid(t *testing.T) {
	bounds := parseBounds("not bounds")
	if bounds != nil {
		t.Error("expected nil for invalid bounds")
	}
}

func TestParseBoundsValid(t *testing.T) {
	bounds := parseBounds("[100,200][300,400]")
	if bounds == nil {
		t.Fatal("expected parsed bounds")
	}
	if len(bounds) != 4 {
		t.Fatalf("expected 4 values, got %d", len(bounds))
	}
	if bounds[0] != 100 || bounds[1] != 200 || bounds[2] != 300 || bounds[3] != 400 {
		t.Errorf("unexpected bounds: %v", bounds)
	}
}

func TestGuessType(t *testing.T) {
	tests := []struct {
		className string
		expected  string
	}{
		{"android.widget.Button", "button"},
		{"android.widget.EditText", "edittext"},
		{"android.widget.ImageView", "image"},
		{"android.widget.TextView", "text"},
		{"android.widget.CheckBox", "checkbox"},
		{"android.widget.RadioButton", "radio"},
		{"android.widget.Switch", "switch"},
		{"android.widget.Spinner", "dropdown"},
		{"android.widget.ListView", "list"},
		{"android.webkit.WebView", "webview"},
		{"com.unknown.CustomView", "view"},
	}

	for _, tt := range tests {
		got := guessType(tt.className)
		if got != tt.expected {
			t.Errorf("guessType(%q) = %q; want %q", tt.className, got, tt.expected)
		}
	}
}

func TestIsInputType(t *testing.T) {
	if !isInputType("android.widget.EditText") {
		t.Error("EditText should be input type")
	}
	if isInputType("android.widget.Button") {
		t.Error("Button should not be input type")
	}
}

func TestLargeXML(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<hierarchy rotation="0">`)
	b.WriteString(`<node index="0" text="" resource-id="" class="android.widget.FrameLayout" package="com.example" content-desc="" checkable="false" checked="false" clickable="false" enabled="true" focusable="false" focused="false" scrollable="false" long-clickable="false" password="false" selected="false" visible-to-user="true" bounds="[0,0][1080,1920]">`)

	for i := 0; i < 50; i++ {
		bounds := fmt.Sprintf("[0,%d][1080,%d]", i*30, i*30+30)
		b.WriteString(`<node index="`)
		b.WriteString(fmt.Sprintf("%d", i%10))
		b.WriteString(`" text="Item `)
		b.WriteString(fmt.Sprintf("%c", 'A'+i%26))
		b.WriteString(`" resource-id="com.example:id/item_`)
		b.WriteString(fmt.Sprintf("%c", 'A'+i%26))
		b.WriteString(`" class="android.widget.Button" package="com.example" content-desc="" checkable="false" checked="false" clickable="true" enabled="true" focusable="true" focused="false" scrollable="false" long-clickable="false" password="false" selected="false" visible-to-user="true" bounds="`)
		b.WriteString(bounds)
		b.WriteString(`"/>`)
	}

	b.WriteString(`</node></hierarchy>`)

	snapshot, err := ParseUIXML(b.String())
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Elements) == 0 {
		t.Error("expected elements in large XML")
	}
}
