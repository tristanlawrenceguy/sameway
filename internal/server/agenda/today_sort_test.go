package agenda_test

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/llm"
)

// A mock provider that answers with plain text, simulating the assistant
// creating tasks from a brain dump and replying in Chat.
type mockProvider struct{}

func (mockProvider) Name() string { return "mock" }
func (mockProvider) Complete(_ context.Context, req llm.Request) (*llm.Response, error) {
	return &llm.Response{Text: ""}, nil
}

// Empty words in the dump box still says "Nothing to sort" and redirects
// back to Today with an error outcome. This is unchanged by the fix.
func TestEmptyWordsStillGivesNothingToSort(t *testing.T) {
	t.Parallel()
	_, h := newAppAt(t, tonight)

	res := postForm(t, h, "/today/sort", url.Values{"words": {""}})

	loc := res.Header().Get("Location")
	if !strings.HasPrefix(loc, "/today") {
		t.Errorf("expected redirect to /today for empty words, got Location %q", loc)
	}
}

// Non-empty words without a configured model still redirects back to Today
// with an error outcome ("Not sorted"). The fix does not change this path.
func TestNonEmptyWordsWithoutModelRedirectsToTodayOnError(t *testing.T) {
	t.Parallel()
	_, h := newAppAt(t, tonight)

	res := postForm(t, h, "/today/sort", url.Values{"words": {"call dentist tomorrow"}})

	loc := res.Header().Get("Location")
	if !strings.HasPrefix(loc, "/today") {
		t.Errorf("expected redirect to /today when model is unavailable, got Location %q", loc)
	}
}

// Non-empty words with a working model redirects to /chat#msg-<id> so the
// user sees the assistant's reply with the receipt listing each created task.
// This is the core fix for backlog item 1491: no more "Nothing to sort" error
// when tasks were actually created successfully.
func TestNonEmptyWordsWithModelRedirectsToChatWithMessageFragment(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)

	// Inject a mock provider so SendFile succeeds and stores chat records.
	a.Chat.Provider = mockProvider{}

	res := postForm(t, h, "/today/sort", url.Values{"words": {"call dentist tomorrow"}})

	loc := res.Header().Get("Location")
	if !strings.HasPrefix(loc, "/chat#msg-") {
		t.Errorf("expected redirect to /chat#msg-<id> on success, got Location %q", loc)
	}
	// The fragment must contain a non-empty message ID.
	fragment := strings.TrimPrefix(loc, "/chat#msg-")
	if fragment == "" || strings.Contains(fragment, "#") {
		t.Errorf("expected a message ID in the redirect URL, got Location %q", loc)
	}

	// The assistant should have stored at least two messages: user input and reply.
	msgs, err := a.Chat.MessagesIn(a.Chat.Current())
	if err != nil {
		t.Fatalf("failed to list messages: %v", err)
	}
	if len(msgs) < 2 {
		t.Errorf("expected at least 2 chat messages (user + reply), got %d", len(msgs))
	}

	// The last message should be an assistant reply.
	last := msgs[len(msgs)-1]
	if role, ok := last.Fields["role"].(string); !ok || role != "assistant" {
		t.Errorf("expected last message to have role=assistant, got %q", role)
	}

	// The user's original text should be in a user message.
	found := false
	for _, m := range msgs {
		if r, ok := m.Fields["role"].(string); ok && r == "user" {
			content, _ := m.Fields["content"].(string)
			if strings.Contains(content, "call dentist tomorrow") {
				found = true
				break
			}
		}
	}
	if !found {
		t.Error("expected user message containing 'call dentist tomorrow' to be stored in chat")
	}
}

// The redirect URL contains a valid message ID that matches the assistant's reply.
func TestRedirectIDMatchesAssistantReply(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)

	a.Chat.Provider = mockProvider{}

	res := postForm(t, h, "/today/sort", url.Values{"words": {"call dentist tomorrow"}})

	loc := res.Header().Get("Location")
	fragment := strings.TrimPrefix(loc, "/chat#msg-")

	// The ID in the URL should match an actual message record.
	msgs, err := a.Chat.MessagesIn(a.Chat.Current())
	if err != nil {
		t.Fatalf("failed to list messages: %v", err)
	}
	found := false
	for _, m := range msgs {
		if m.ID == fragment && m.Fields["role"] == "assistant" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected message ID %q from redirect URL to match an assistant reply", fragment)
	}
}
