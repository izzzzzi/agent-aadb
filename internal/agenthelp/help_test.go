package agenthelp

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRootHelp(t *testing.T) {
	help := RootHelp()
	if !help.OK {
		t.Error("help should have OK=true")
	}
	if help.Tool != "aadb" {
		t.Errorf("expected tool 'aadb', got %s", help.Tool)
	}
	if help.Audience != "llm_agent" {
		t.Errorf("expected audience 'llm_agent', got %s", help.Audience)
	}
	if help.Kind != "agent_help" {
		t.Errorf("expected kind 'agent_help', got %s", help.Kind)
	}
	if help.AgentPromptCommand != "aadb prompt" {
		t.Errorf("expected prompt command 'aadb prompt', got %s", help.AgentPromptCommand)
	}
}

func TestRootHelpHasDocs(t *testing.T) {
	help := RootHelp()
	if len(help.Docs) < 2 {
		t.Error("expected at least 2 docs")
	}
	if help.Docs[0] != "AGENT_INSTRUCTIONS.md" {
		t.Errorf("expected AGENT_INSTRUCTIONS.md, got %s", help.Docs[0])
	}
}

func TestRootHelpHasWorkflow(t *testing.T) {
	help := RootHelp()
	if len(help.Workflow) == 0 {
		t.Error("expected workflow entries")
	}

	// Should mention connect and observe
	foundConnect := false
	foundObserve := false
	for _, w := range help.Workflow {
		if strings.Contains(w, "connect") {
			foundConnect = true
		}
		if strings.Contains(w, "observe") {
			foundObserve = true
		}
	}
	if !foundConnect {
		t.Error("workflow should mention connect")
	}
	if !foundObserve {
		t.Error("workflow should mention observe")
	}
}

func TestRootHelpHasCommands(t *testing.T) {
	help := RootHelp()
	if len(help.Commands) == 0 {
		t.Error("expected commands")
	}

	required := []string{"connect", "observe", "tap", "session_close", "doctor"}
	for _, cmd := range required {
		if _, ok := help.Commands[cmd]; !ok {
			t.Errorf("missing required command: %s", cmd)
		}
	}
}

func TestGroupHelp(t *testing.T) {
	help, ok := GroupHelp("session")
	if !ok {
		t.Fatal("expected session group help")
	}
	if help.CommandGroup != "session" {
		t.Errorf("expected group 'session', got %s", help.CommandGroup)
	}
	if _, ok := help.Commands["exec"]; !ok {
		t.Error("session group should have exec command")
	}
}

func TestGroupHelpUnknown(t *testing.T) {
	_, ok := GroupHelp("nonexistent")
	if ok {
		t.Error("should not find unknown group")
	}
}

func TestPrompt(t *testing.T) {
	prompt := Prompt()
	if !prompt.OK {
		t.Error("prompt should have OK=true")
	}
	if prompt.Tool != "aadb" {
		t.Errorf("expected 'aadb', got %s", prompt.Tool)
	}
	if prompt.Kind != "agent_prompt" {
		t.Errorf("expected kind 'agent_prompt', got %s", prompt.Kind)
	}
	if prompt.Prompt == "" {
		t.Error("prompt should not be empty")
	}
}

func TestPromptContent(t *testing.T) {
	prompt := Prompt()
	requiredTerms := []string{"aadb", "connect", "observe", "tap", "sid", "session", "close"}
	for _, term := range requiredTerms {
		if !strings.Contains(prompt.Prompt, term) {
			t.Errorf("prompt should contain '%s'", term)
		}
	}
}

func TestRootHelpJSONSerializable(t *testing.T) {
	help := RootHelp()
	body, err := json.Marshal(help)
	if err != nil {
		t.Fatal(err)
	}
	if len(body) == 0 {
		t.Error("serialized help should not be empty")
	}

	// Ensure it's valid JSON
	var decoded map[string]any
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["ok"] != true {
		t.Error("ok should be true in serialized JSON")
	}
}

func TestPromptJSONSerializable(t *testing.T) {
	prompt := Prompt()
	body, err := json.Marshal(prompt)
	if err != nil {
		t.Fatal(err)
	}
	if len(body) == 0 {
		t.Error("serialized prompt should not be empty")
	}

	var decoded map[string]any
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["ok"] != true {
		t.Error("ok should be true")
	}
}
