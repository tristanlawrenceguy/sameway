package agenda_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// titlesIn is the order the given titles come in on the page.
func titlesIn(page string, titles ...string) string {
	at := map[int]string{}
	var order []int
	for _, title := range titles {
		if i := strings.Index(page, ">"+title+"</a>"); i >= 0 {
			at[i] = title
			order = append(order, i)
		}
	}
	for i := range order {
		for j := i + 1; j < len(order); j++ {
			if order[j] < order[i] {
				order[i], order[j] = order[j], order[i]
			}
		}
	}
	var out []string
	for _, i := range order {
		out = append(out, at[i])
	}
	return strings.Join(out, ", ")
}

// One order says Today on any day: what is due today, then what is late,
// yesterday's before last week's. A short day is read whole in it, under
// its own headings and with no Start with; a long one takes its three from
// it, after what matters, and lists the rest in it; GET /api/today says
// what is late the same way.
func TestDueTodayComesBeforeWhatIsLateNearestFirst(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)
	day := func(n int) string { return tonight.AddDate(0, 0, n).Format("2006-01-02") }
	a.Store.Create("task", map[string]any{"title": "Return library books", "due": day(-9)})
	a.Store.Create("task", map[string]any{"title": "Water the plants", "due": day(-1)})
	a.Store.Create("task", map[string]any{"title": "Pay rent", "due": day(0)})
	page := get(t, h, "/today").Body.String()
	if got := titlesIn(page, "Return library books", "Water the plants", "Pay rent"); got != "Pay rent, Water the plants, Return library books" {
		t.Errorf("three tasks, one due today, one a day late, one nine: read in the order %s", got)
	}
	if tasks, late := strings.Index(page, "<h2>Tasks</h2>"), strings.Index(page, "<h2>Overdue</h2>"); tasks < 0 || late < tasks || strings.Contains(page, "Start with") {
		t.Errorf("a short day is read whole, Tasks then Overdue, nothing named to start with: %s", truncate(page))
	}
	if !strings.Contains(page, "2 tasks are overdue, the oldest from "+tonight.AddDate(0, 0, -9).Format("Mon 2 Jan")) {
		t.Errorf("the oldest is the one nine days late: %s", truncate(page))
	}

	a.Store.Create("task", map[string]any{"title": "Clean the fridge", "due": day(-3)})
	a.Store.Create("task", map[string]any{"title": "Call the plumber", "due": day(-2)})
	a.Store.Create("task", map[string]any{"title": "File the tax return", "due": day(-8), "tags": []any{"important"}})
	page = get(t, h, "/today").Body.String()
	start, rest := strings.Index(page, "Start with these"), strings.Index(page, "The rest")
	if start < 0 || rest < start {
		t.Fatalf("six tasks start with three: %s", truncate(page))
	}
	all := []string{"Return library books", "Water the plants", "Pay rent", "Clean the fridge", "Call the plumber", "File the tax return"}
	if got := titlesIn(page[start:rest], all...); got != "File the tax return, Pay rent, Water the plants" {
		t.Errorf("the one marked important, eight days late, then the one due today, then yesterday's are the three, in the order %s", got)
	}
	if got := titlesIn(page[rest:], all...); got != "Call the plumber, Clean the fridge, Return library books" {
		t.Errorf("the rest, late two, three and nine days, are listed in the order %s", got)
	}
	var api struct {
		Late []struct{ Title string }
	}
	json.Unmarshal(get(t, h, "/api/today").Body.Bytes(), &api)
	if len(api.Late) != 5 || api.Late[0].Title != "Water the plants" || api.Late[4].Title != "Return library books" {
		t.Errorf("an agent reads what is late nearest first: %+v", api.Late)
	}
}

// The rest of a pile is not printed whole: the twenty nearest are listed
// under the fold and the others counted, a link from the task list.
func TestTheRestOfAPileIsCountedNotPrintedWhole(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)
	day := func(n int) string { return tonight.AddDate(0, 0, n).Format("2006-01-02") }
	for i := 1; i <= 23; i++ {
		a.Store.Create("task", map[string]any{"title": fmt.Sprintf("Errand %02d", i), "due": day(-i)})
	}
	page := get(t, h, "/today").Body.String()
	_, folded, _ := strings.Cut(page, "The rest")
	folded, _, _ = strings.Cut(folded, "</details>")
	if !strings.Contains(page, "23 tasks are late or due.") || !strings.Contains(folded, `20<span class="sw-visually-hidden"> tasks</span>`) {
		t.Fatalf("23 late tasks: three to start with and the rest counted as 20: %s", truncate(page))
	}
	if rows := strings.Count(folded, `<li class="sw-row">`); rows != 20 || strings.Contains(folded, "more in") {
		t.Errorf("a rest of 20 is listed whole, with no line after it: %d rows", rows)
	}
	for i := 24; i <= 28; i++ {
		a.Store.Create("task", map[string]any{"title": fmt.Sprintf("Errand %02d", i), "due": day(-i)})
	}
	page = get(t, h, "/today").Body.String()
	_, folded, _ = strings.Cut(page, "The rest")
	folded, _, _ = strings.Cut(folded, "</details>")
	if rows := strings.Count(folded, `<li class="sw-row">`); rows != 20 || !strings.Contains(folded, `5 more in <a class="sw-link" href="/t/task">Tasks</a>.`) {
		t.Errorf("a rest of 25 lists the 20 nearest and counts 5 more in Tasks: %d rows: %s", rows, truncate(folded))
	}
	if !strings.Contains(folded, "Errand 23") || strings.Contains(folded, "Errand 24") {
		t.Error("after the three (1 to 3 days late) the 20 listed are those 4 to 23 days late; 24 to 28 are the 5 counted")
	}
}
