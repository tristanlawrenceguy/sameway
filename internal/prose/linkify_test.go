package prose

import (
	"strings"
	"testing"
)

// Bare internal paths and external URLs in markdown become clickable links,
// so a body that mentions /t/note/abc123 shows it as an anchor with class
// "sw-link", not as plain black text. Markdown syntax links are not double-
// linked (acceptance 1454: raw URL references in body text).
func TestBarePathsBecomeLinks(t *testing.T) {
	t.Parallel()

	// A bare /t/note/ path in a paragraph should become an <a class="sw-link">.
	out := string(Render("Continued from /t/note/64kphdhge4f22j44.", 2))
	if !strings.Contains(out, `<a class="sw-link" href="/t/note/64kphdhge4f22j44">`) {
		t.Errorf("bare internal path should become a link:\n%s", out)
	}

	// The rendered output should not contain the raw unlinked path as text.
	if strings.Contains(out, ">/t/note/64kphdhge4f22j44.</a>") {
		t.Errorf("link display text should be humanized, not the raw path:\n%s", out)
	}

	// A bare /t/task/ path too.
	out = string(Render("See also /t/task/w4pbtyceodfmolxo for details.", 2))
	if !strings.Contains(out, `<a class="sw-link" href="/t/task/w4pbtyceodfmolxo">`) {
		t.Errorf("bare task path should become a link:\n%s", out)
	}

	// An external URL in text becomes a link too.  Outward adds target/rel
	// so the assertion must allow attributes between href and the closing >.
	out = string(Render("Read more at https://example.com/guide.", 2))
	if !strings.Contains(out, `class="sw-link"`) ||
		!strings.Contains(out, `href="https://example.com/guide"`) {
		t.Errorf("bare external URL should become a sw-link:\n%s", out)
	}

	// A Markdown syntax link [text](/t/note/id) must NOT be double-linked:
	// it should appear once as an <a>, not twice.
	out = string(Render("See [the note](/t/note/seeds1).", 2))
	if !strings.Contains(out, `<a href="/t/note/seeds1">`) {
		t.Errorf("Markdown link should still render:\n%s", out)
	}
	if strings.Count(out, `href="/t/note/seeds1"`) > 1 {
		t.Errorf("Markdown link must not be double-linked:\n%s", out)
	}

	// Multiple bare paths in one paragraph all become links.
	out = string(Render("From /t/note/aaa and /t/task/bbb.", 2))
	if !strings.Contains(out, `<a class="sw-link" href="/t/note/aaa">`) {
		t.Errorf("first path should be a link:\n%s", out)
	}
	if !strings.Contains(out, `<a class="sw-link" href="/t/task/bbb">`) {
		t.Errorf("second path should also be a link:\n%s", out)
	}

	// A Markdown syntax link and a bare path in the same paragraph: both
	// should be links, with no double-linking.
	out = string(Render("See [the note](/t/note/seeds1) or /t/task/w4pbtyceodfmolxo.", 2))
	if !strings.Contains(out, `<a href="/t/note/seeds1">`) {
		t.Errorf("Markdown link should render:\n%s", out)
	}
	if strings.Count(out, `href="/t/note/seeds1"`) > 1 {
		t.Errorf("Markdown link must not be double-linked:\n%s", out)
	}
	if !strings.Contains(out, `<a class="sw-link" href="/t/task/w4pbtyceodfmolxo">`) {
		t.Errorf("bare path should also become a sw-link:\n%s", out)
	}

	// Plain text without any paths stays as-is.
	out = string(Render("Just words with no links.", 2))
	if !strings.Contains(out, "Just words with no links.") {
		t.Errorf("plain text should pass through unchanged:\n%s", out)
	}
}
