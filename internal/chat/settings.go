package chat

import (
	"strings"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/llm"
	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/workspace"
)

// A person changes a setting by asking for it, so the settings are a tool
// rather than a page of forms. The list comes from the workspace package,
// which owns workspace.yaml, so a setting added there is offered here
// without anything else changing.

var settingOp = Op{Title: "Change a setting", Traits: Traits{Idempotent: true},
	Access: ForOwner,
	Doing:  func(a callArgs) string { return "Changing " + or(a.Key, "a setting") },
	Asks:   (*Service).askSetting,
	Run:    func(s *Service, a toolArgs, call llm.ToolCall) toolResult { return s.setSetting(a.Key, a.Value) },
	Tool: llm.Tool{
		Name:        "set_setting",
		Description: "Change one setting of this workspace, by key and value, when the person asks for it, and say so. Most happen at once and can be undone; one that sends the conversation or a secret somewhere else, lets a program run, or opens the workspace to others cannot be taken back, so this call puts it to the person and nothing changes until they say yes. The settings: " + workspace.SettingsDoc() + ". The other keys set up a model, devices or a meeting service; one ending _env takes the NAME of an environment variable, never the key or token itself.",
		Schema: obj(map[string]any{
			"key":   map[string]any{"type": "string", "enum": workspace.SettingKeys()},
			"value": map[string]any{"type": "string"},
		}, "key", "value"),
	}}

// setSetting changes one line of workspace.yaml and says what it now is.
func (s *Service) setSetting(key, value string) toolResult {
	if s.SetSetting == nil {
		return fail("this workspace has no settings file")
	}
	if why := s.onPhoneAlready(key, strings.TrimSpace(value)); why != "" {
		return fail("%s", why) // phone.go
	}
	done, err := s.Apply(records.Op{Type: records.SettingOp, ID: key, After: map[string]any{"value": value}})
	if err != nil {
		// What the setting is for, which the tool's description names
		// only for the technical ones (workspace/settings_doc.go).
		if doc := workspace.SettingDoc(key); doc != "" {
			return fail("%v. %s is %s", err, key, doc)
		}
		return fail("%v", err)
	}
	note := ""
	if key == "server.addr" {
		note = ", from the next start"
	}
	// Joining a tailnet takes a few seconds and then needs the person; the
	// assistant hears the first step so it can tell them, and the chat has
	// it too, for when the change was the person's Yes to a question.
	if (key == "tailnet.name" || strings.HasPrefix(key, "publish.")) && s.Tailnet != nil {
		note = ". " + s.Tailnet(20*time.Second)
	}
	return toolResult{text: key + " is now " + value + note, change: &records.Change{Action: "set", Component: key, Detail: value, Ops: done}}
}
