package server_test

import (
	"net/url"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/app"
	"github.com/tristanlawrenceguy/sameway/internal/llm"
)

// Sameway as an app on a phone is the same program, saying and offering
// what is true there. The card that connects a model offers a key, the
// two ways a phone has, and says why a subscription is not one; nothing
// names Claude Code, Ollama or a program to install. Help says this
// phone, and leaves out what a phone has no use for: the bookmarks bar,
// the AI apps on a computer, speech-to-text to fetch, installing it as
// an app. The same workspace on a computer says none of this.
func TestOnAPhoneOnlyWhatAPhoneCanDoIsOffered(t *testing.T) {
	t.Parallel()
	a, h := newAppWith(t, app.Options{Phone: true})
	a.Chat.Provider, a.Chat.ProviderErr = nil, llm.ErrNotConfigured
	card := get(t, h, "/").Body.String()
	card = card[strings.Index(card, `class="sw-connect`):]
	for _, want := range []string{"An Anthropic API key", "An OpenRouter key", "A Claude or ChatGPT subscription", "another app on a phone cannot use it"} {
		if !strings.Contains(card, want) {
			t.Errorf("the card on a phone should say %q", want)
		}
	}
	for _, not := range []string{"Ollama", "this computer", "Use your subscription", "Install the program"} {
		if strings.Contains(card, not) {
			t.Errorf("the card on a phone should not say %q", not)
		}
	}

	help := get(t, h, "/help").Body.String()
	for _, want := range []string{"What this phone can do", "Reminders: show in Sameway while it is open on this phone", "Send reminders as notifications", "done on a computer, not on a phone"} {
		if !strings.Contains(help, want) {
			t.Errorf("Help on a phone should say %q", want)
		}
	}
	for _, not := range []string{"this computer", "This computer", "bookmarks bar", "Your AI apps", "Get speech-to-text", "Sameway as an app", `href="/apps"`} {
		if strings.Contains(help, not) {
			t.Errorf("Help on a phone should not say %q", not)
		}
	}

	_, desk := newApp(t)
	there := get(t, desk, "/help").Body.String()
	for _, want := range []string{"What this computer can do", "bookmarks bar", "Sameway as an app"} {
		if !strings.Contains(there, want) {
			t.Errorf("Help on a computer should still say %q", want)
		}
	}
}

// On a phone the assistant is told where it is, and does not try to put
// the workspace on the person's phone, where it already is: the setting
// is refused with what to tell them, and nothing is asked or changed.
func TestOnAPhoneTheAssistantKnowsWhereItIs(t *testing.T) {
	t.Parallel()
	a, h := newAppWith(t, app.Options{Phone: true})
	model := &scripted{steps: []*llm.Response{
		toolCall("set_setting", map[string]any{"key": "tailnet.name", "value": "home"}),
		{Text: "It is already on this phone."},
	}}
	a.Chat.Provider, a.Chat.ProviderErr = model, nil
	postForm(t, h, "/chat", url.Values{"message": {"I want this on my phone"}, "from": {"/"}})
	if len(model.seen) < 2 {
		t.Fatalf("the model should be asked, then told the setting was refused: %d requests", len(model.seen))
	}
	if sys := model.seen[0].System; !strings.Contains(sys, "running on the person's phone") || !strings.Contains(sys, "Say this phone") {
		t.Error("the assistant should be told it is on a phone")
	}
	last := model.seen[1].Messages[len(model.seen[1].Messages)-1]
	if len(last.ToolResults) != 1 || !last.ToolResults[0].IsError || !strings.Contains(last.ToolResults[0].Content, "already on the person's phone") {
		t.Errorf("the setting should be refused with why: %+v", last.ToolResults)
	}
	if got := a.Workspace.Get("tailnet.name"); got != "" {
		t.Errorf("tailnet.name should be unset, got %q", got)
	}
	if page := get(t, h, "/").Body.String(); strings.Contains(page, "sw-proposal") && strings.Contains(page, "Tailscale") {
		t.Error("nothing about Tailscale should be put to the person")
	}

	b, desk := newApp(t)
	there := &scripted{}
	b.Chat.Provider, b.Chat.ProviderErr = there, nil
	postForm(t, desk, "/chat", url.Values{"message": {"hello"}, "from": {"/"}})
	if len(there.seen) == 0 || strings.Contains(there.seen[0].System, "running on the person's phone") {
		t.Error("on a computer the assistant is not told it is on a phone")
	}
}
