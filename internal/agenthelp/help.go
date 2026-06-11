package agenthelp

type HelpPayload struct {
	OK                 bool              `json:"ok"`
	Tool               string            `json:"tool"`
	Audience           string            `json:"audience"`
	Kind               string            `json:"kind"`
	CommandGroup       string            `json:"command_group,omitempty"`
	AgentPromptCommand string            `json:"agent_prompt_command"`
	Docs               []string          `json:"docs,omitempty"`
	Workflow           []string          `json:"workflow"`
	Commands           map[string]string `json:"commands"`
}

type PromptPayload struct {
	OK       bool   `json:"ok"`
	Tool     string `json:"tool"`
	Audience string `json:"audience"`
	Kind     string `json:"kind"`
	Prompt   string `json:"prompt"`
}

func RootHelp() HelpPayload {
	return HelpPayload{
		OK: true, Tool: "aadb", Audience: "llm_agent", Kind: "agent_help",
		AgentPromptCommand: "aadb prompt",
		Docs:               []string{"AGENT_INSTRUCTIONS.md", "README.md"},
		Workflow: []string{
			"Start with aadb connect --auto -n NAME to bootstrap a device session",
			"Keep returned sid and follow next_commands",
			"Use aadb observe -s SID --width 540 to understand what's on screen",
			"Use refs (@e1, @i1) from observe for precise tapping and typing",
			"Use aadb page read -s SID --limit 80 for text content",
			"Use aadb session exec -s SID -- <adb shell command> for raw commands",
			"Always close sessions with aadb session close -s SID when finished",
		},
		Commands: map[string]string{
			"connect":     "aadb connect --auto -n NAME",
			"connect_usb": "aadb connect -s SERIAL -n NAME",
			"observe":     "aadb observe -s SID --width 540",
			"tap":         "aadb tap -s SID --ref @e1",
			"tap_coords":  "aadb tap -s SID 540 960",
			"type":        "aadb type -s SID --text \"hello\"",
			"key":         "aadb key -s SID HOME",
			"scroll":      "aadb scroll -s SID down --pages 3",
			"wait":        "aadb wait -s SID --text \"Submit\" --timeout 10000",
			"session_exec": "aadb session exec -s SID -- \"dumpsys battery\"",
			"session_read": "aadb session read -s SID --seq 1 --limit 50",
			"session_list": "aadb session list",
			"session_close": "aadb session close -s SID",
			"doctor":       "aadb doctor",
			"device_info":  "aadb device info -s SID",
			"app_list":     "aadb app list -s SID",
			"screenshot":   "aadb screenshot -s SID --file output.png",
			"shell":        "aadb shell -s SID -- \"command\"",
			"prompt":       "aadb prompt",
		},
	}
}

func GroupHelp(name string) (HelpPayload, bool) {
	groups := map[string]HelpPayload{
		"session": {
			OK: true, Tool: "aadb", Audience: "llm_agent", Kind: "agent_help",
			CommandGroup: "session", AgentPromptCommand: "aadb prompt",
			Workflow: []string{
				"Use returned sid values to continue device workflows",
				"List sessions when you need to recover active sid values",
				"Always close sessions when finished",
			},
			Commands: map[string]string{
				"exec":  "aadb session exec -s SID -- \"command\"",
				"read":  "aadb session read -s SID --seq 1 --limit 50",
				"list":  "aadb session list",
				"close": "aadb session close -s SID",
				"gc":    "aadb session gc",
			},
		},
		"device": {
			OK: true, Tool: "aadb", Audience: "llm_agent", Kind: "agent_help",
			CommandGroup: "device", AgentPromptCommand: "aadb prompt",
			Workflow: []string{
				"List connected devices first",
				"Get device info to understand capabilities",
			},
			Commands: map[string]string{
				"list": "aadb device list",
				"info": "aadb device info -s SID",
			},
		},
	}
	payload, ok := groups[name]
	return payload, ok
}

func Prompt() PromptPayload {
	return PromptPayload{
		OK: true, Tool: "aadb", Audience: "llm_agent", Kind: "agent_prompt",
		Prompt: `You are using aadb, an Android Debug Bridge CLI for LLM agents.
All operational commands return JSON.

Start with aadb connect --auto -n NAME to bootstrap a device session.
Save the returned sid, then use aadb observe -s SID --width 540 for screen understanding.
Use refs from observe output: @e1 (elements), @i1 (inputs).
Tap: aadb tap -s SID --ref @e1 or aadb tap -s SID 540 960
Type: aadb type -s SID --text "hello"
Keys: aadb key -s SID HOME|BACK|ENTER|VOLUME_UP
Scroll: aadb scroll -s SID down --pages 3
Deep link: aadb open -s SID "https://..."
Shell: aadb session exec -s SID -- "dumpsys battery"
Read output: aadb session read -s SID --seq 1 --limit 50
Apps: aadb app list -s SID | aadb app launch -s SID com.example
Screenshot: aadb screenshot -s SID --file output.png
Doctor: aadb doctor
Always close sessions with aadb session close -s SID when finished.`,
	}
}
