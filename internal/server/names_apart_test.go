package server_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/look"
	"github.com/tristanlawrenceguy/sameway/internal/when"
)

// Two records with one title are told apart wherever they are listed
// together, by the day that matters to them, so no two controls on the
// page share a name and no two links of one name go to different pages
// (WCAG 2.4.6, 2.4.9; a getByRole that matches two is refused). A title
// that is its own keeps its plain name: the words are added only when
// needed, hidden, after the visible title.

// sameNames is every pair of controls on a page that cannot be told apart:
// one kind and one name, and for links, different places.
func sameNames(t *testing.T, page string) []string {
	t.Helper()
	o, err := look.Page(page)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{}
	var out []string
	for _, c := range o.Controls {
		if c.Hidden || c.Name == "" {
			continue
		}
		k := c.Kind + " " + strings.ToLower(c.Name)
		if at, ok := seen[k]; ok && (c.Kind != "link" || at != c.Href) {
			out = append(out, k)
		}
		seen[k] = c.Href
	}
	return out
}

// names is the names of the controls of one kind on a page.
func names(t *testing.T, page, kind string) []string {
	t.Helper()
	o, err := look.Page(page)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, c := range o.Controls {
		if c.Kind == kind && !c.Hidden {
			out = append(out, c.Name)
		}
	}
	return out
}

func has(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

// seedTwins makes two tasks called Call plumber, one overdue and one due
// next week, and one task whose title is its own; it answers the words
// each twin is told apart by.
func seedTwins(t *testing.T, h http.Handler) (overdue, later string) {
	t.Helper()
	a, b := tonight.AddDate(0, 0, -3), tonight.AddDate(0, 0, 4)
	for _, task := range []map[string]any{
		{"title": "Call plumber", "due": a.Format("2006-01-02")},
		{"title": "Call plumber", "due": b.Format("2006-01-02")},
		{"title": "Pay water bill", "due": a.Format("2006-01-02")},
	} {
		wantStatus(t, postJSON(t, h, http.MethodPost, "/api/task", task), http.StatusCreated)
	}
	// The day as every page says it (internal/when), from the date the task
	// was given: its UTC date read back near midnight was a day out.
	day := func(d time.Time) string { return when.Relative(when.Store(d, true), tonight, false) }
	return "due " + day(a), "due " + day(b)
}

func TestRepeatedTitlesAreToldApartOnTheirList(t *testing.T) {
	t.Parallel()
	_, h := newAppAt(t, tonight)
	overdue, later := seedTwins(t, h)
	page := get(t, h, "/t/task").Body.String()
	if same := sameNames(t, page); len(same) > 0 {
		t.Errorf("controls on the task list share a name: %v", same)
	}
	boxes, links := names(t, page, "checkbox"), names(t, page, "link")
	for _, want := range []string{"Done Call plumber (" + overdue + ")", "Done Call plumber (" + later + ")", "Done Pay water bill"} {
		if !has(boxes, want) {
			t.Errorf("no box named %q; boxes are %q", want, boxes)
		}
	}
	for _, want := range []string{"Call plumber (" + overdue + ")", "Call plumber (" + later + ")", "Pay water bill"} {
		if !has(links, want) {
			t.Errorf("no link named %q", want)
		}
	}
	// Said once: the title shows, the words that tell it apart go into the aria-label.
	if !strings.Contains(page, `aria-label="Call plumber (`+overdue+")") {
		t.Errorf("the words that tell a row apart are in the link's aria-label\n%s", truncate(page))
	}
}

func TestRepeatedTitlesAreToldApartInABlockAndItsControlsAreNamedAfterIt(t *testing.T) {
	t.Parallel()
	_, h := newAppAt(t, tonight)
	overdue, _ := seedTwins(t, h)
	for _, label := range []string{"Up next", "Everything to do"} {
		wantStatus(t, postJSON(t, h, http.MethodPost, "/api/block", map[string]any{"component": "collection", "props": map[string]any{"type": "task", "label": label}}), http.StatusCreated)
	}
	page := get(t, h, "/").Body.String()
	for _, want := range []string{"Remove Up next", "Remove Everything to do"} {
		if !has(names(t, page, "button"), want) {
			t.Errorf("a block's Remove is named after its label: no %q in %q", want, names(t, page, "button"))
		}
	}
	for _, want := range []string{"Expand Up next", "Call plumber (" + overdue + ")"} {
		if !has(names(t, page, "link"), want) {
			t.Errorf("no link named %q", want)
		}
	}
	if !has(names(t, page, "checkbox"), "Done Call plumber ("+overdue+")") {
		t.Errorf("a list's box names its record and what tells it apart: %q", names(t, page, "checkbox"))
	}
	if strings.Contains(page, "Remove collection") {
		t.Errorf("a block with a label is not named by its component")
	}
}

func TestRepeatedTitlesAreToldApartInSearchAndTheLog(t *testing.T) {
	t.Parallel()
	_, h := newAppAt(t, tonight)
	overdue, later := seedTwins(t, h)
	results := get(t, h, "/search?q=plumber").Body.String()
	if same := sameNames(t, results); len(same) > 0 {
		t.Errorf("search results share a name: %v", same)
	}
	// A result is told apart as its row and its log entry are, by its
	// day (design/foundations/names.md).
	linkNames := names(t, results, "link")
	if !has(linkNames, "Call plumber — tasks ("+overdue+")") || !has(linkNames, "Call plumber — tasks ("+later+")") {
		t.Errorf("a result says what tells it apart, as its row does: %q", linkNames)
	}
	log := get(t, h, "/activity").Body.String()
	if same := sameNames(t, log); len(same) > 0 {
		t.Errorf("activity entries share a name: %v", same)
	}
	buttons := names(t, log, "button")
	for _, want := range []string{"Undo created task Call plumber (" + overdue + ")", "Undo created task Call plumber (" + later + ")", "Undo created task Pay water bill"} {
		if !has(buttons, want) {
			t.Errorf("no %q in %q", want, buttons)
		}
	}
}

// Notes have no day: they are told apart by which came first (first of 2),
// the same words on their list and in the log. The first is bare; the rest
// carry an ordinal label ("second of 2"), never a raw timestamp or id.
func TestUndatedTwinsAreToldApartByWhichCameFirst(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)
	for range 2 {
		wantStatus(t, postJSON(t, h, http.MethodPost, "/api/note", map[string]any{"title": "Meeting notes"}), http.StatusCreated)
	}
	list := get(t, h, "/t/note").Body.String()
	if same := sameNames(t, list); len(same) > 0 {
		t.Errorf("two notes alike share a name: %v", same)
	}
	var told []string
	for _, n := range names(t, list, "link") {
		if strings.HasPrefix(n, "Meeting notes (") {
			told = append(told, strings.TrimPrefix(n, "Meeting notes "))
		}
	}
	// The first twin is bare; only the second carries a suffix.
	if len(told) != 1 || !strings.Contains(told[0], " of 2)") {
		t.Fatalf("the non-first duplicate note link should carry 'second of 2'; got: %q", told)
	}
	if strings.Contains(strings.Join(told, ""), "(id ") {
		t.Fatalf("two notes alike are told apart by id instead of ordinal: %q", told)
	}
	log := names(t, get(t, h, "/activity").Body.String(), "button")
	for _, w := range told {
		if !has(log, "Undo created note Meeting notes "+w) {
			t.Errorf("the log tells them apart as their list does: no %q in %q", w, log)
		}
	}
}

// On a board every card has a Status and a Move; each is named after its
// card, and two cards alike after what tells them apart.
func TestABoardNamesEachCardsChoiceAfterIt(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)
	for range 2 {
		wantStatus(t, postJSON(t, h, http.MethodPost, "/api/project", map[string]any{"title": "Garden"}), http.StatusCreated)
	}
	wantStatus(t, postJSON(t, h, http.MethodPost, "/api/block", map[string]any{"component": "collection", "props": map[string]any{"type": "project", "as": "board", "label": "Projects"}}), http.StatusCreated)
	page := get(t, h, "/").Body.String()
	if same := sameNames(t, page); len(same) > 0 {
		t.Errorf("a board's controls share a name: %v", same)
	}
	for _, kind := range []string{"listbox", "button"} {
		n := 0
		for _, name := range names(t, page, kind) {
			if strings.HasPrefix(name, "Status for Garden (") || strings.HasPrefix(name, "Move Garden (") {
				n++
			}
		}
		// First card is bare; only the second carries apart text.
		if n != 1 {
			t.Errorf("each card's %s is named after it: %q", kind, names(t, page, kind))
		}
	}
}

// Two things alike on one month are told apart by their days; one alike
// in another month is not met there, so needs nothing.
func TestACalendarTellsLikeEventsApartByTheirDays(t *testing.T) {
	t.Parallel()
	_, h := newAppAt(t, tonight)
	now := tonight
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	for _, d := range []time.Time{first, first.AddDate(0, 0, 1), first.AddDate(0, 2, 0)} {
		wantStatus(t, postJSON(t, h, http.MethodPost, "/api/task", map[string]any{"title": "Water ferns", "due": d.Format("2006-01-02")}), http.StatusCreated)
	}
	wantStatus(t, postJSON(t, h, http.MethodPost, "/api/block", map[string]any{"component": "calendar", "props": map[string]any{"type": "task"}}), http.StatusCreated)
	page := get(t, h, "/").Body.String()
	if same := sameNames(t, page); len(same) > 0 {
		t.Errorf("a calendar's events share a name: %v", same)
	}
	// The day as every page says it (internal/when), from the date the task
	// was given: its UTC date read back near midnight was a day out.
	day := func(d time.Time) string { return when.Relative(when.Store(d, true), tonight, false) }
	links := names(t, page, "link")
	for _, d := range []time.Time{first, first.AddDate(0, 0, 1)} {
		if !has(links, "Water ferns (on "+day(d)+")") {
			t.Errorf("no link Water ferns on %s in %q", day(d), links)
		}
	}
}

// Undated types (notes) use clean ordinal labels, not timestamp suffixes.
// First is bare, rest carry ordinal labels ("second of 3"), never "(added …)".
func TestUndatedTwinsUseOrdinalDisambiguationNotTimestamps(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)
	for range 3 {
		wantStatus(t, postJSON(t, h, http.MethodPost, "/api/note", map[string]any{"title": "Dentist appointment"}), http.StatusCreated)
	}
	list := get(t, h, "/t/note").Body.String()
	if same := sameNames(t, list); len(same) > 0 {
		t.Errorf("duplicate notes share a name: %v", same)
	}
	var told []string
	for _, n := range names(t, list, "link") {
		if strings.HasPrefix(n, "Dentist appointment (") {
			told = append(told, strings.TrimPrefix(n, "Dentist appointment "))
		}
	}
	// First twin is bare; second and third carry ordinal suffixes.
	if len(told) != 2 {
		t.Fatalf("expected two disambiguated links (second/third of 3), got %d: %q", len(told), told)
	}
	for _, w := range told {
		if !strings.Contains(w, " of 3)") {
			t.Errorf("link context %q should contain ' of 3)'; notes with duplicate titles use ordinal labels like second/third of N, not timestamp suffixes", w)
		}
	}
	if strings.Contains(list, "(added ") {
		t.Fatalf("the notes listing page contains '(added …)' which is an internal timestamp leaked into user-facing text; duplicate titles should use ordinal labels like 'first of 3', not raw timestamps")
	}
	log := names(t, get(t, h, "/activity").Body.String(), "button")
	for _, w := range told {
		if !has(log, "Undo created note Dentist appointment "+w) {
			t.Errorf("the log tells them apart as their list does: no %q in %q", "Dentist appointment "+w, log)
		}
	}
	for _, b := range log {
		if strings.Contains(b, "(added ") && !strings.Contains(b, "Undo created note Dentist appointment") {
			t.Errorf("activity button contains timestamp suffix '%s'; should use ordinal labels", truncate(b))
		}
	}
}
