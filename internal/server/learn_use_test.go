package server_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/llm"
	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/store"
)

// asked are the questions waiting for the owner, each with its reason.
func asked(a interface{ Proposals() []*store.Record }) []string {
	var out []string
	for _, p := range a.Proposals() {
		out = append(out, fmt.Sprint(p.Fields["summary"], " ", p.Fields["detail"]))
	}
	return out
}

// The same task made three times, a week apart, is offered its repeat,
// with the reason in a sentence: yes puts it on the last one, where it
// can be undone; it is asked once; and what has no rhythm is not asked.
func TestATaskMadeAgainEachWeekIsOfferedItsRepeat(t *testing.T) {
	t.Parallel()
	a, _ := newApp(t)
	a.Automate.StartWorker()
	written(t, a.Store, "created", "task", "", map[string]any{"title": "Put the bins out", "due": "2026-11-05"})
	written(t, a.Store, "created", "task", "", map[string]any{"title": "Call the dentist", "due": "2026-11-06"})
	written(t, a.Store, "created", "task", "", map[string]any{"title": "put the bins out", "due": "2026-11-12"})
	if got := asked(a.Chat); len(got) != 0 {
		t.Fatalf("twice is not yet a habit: %q", got)
	}
	// As a page makes one: empty, then its name, then its day.
	third := written(t, a.Store, "created", "task", "", map[string]any{"title": "New task"})
	written(t, a.Store, "updated", "task", third.ID, map[string]any{"title": "Put the bins out"})
	if got := asked(a.Chat); len(got) != 0 {
		t.Fatalf("with no day yet it is not the third: %q", got)
	}
	written(t, a.Store, "updated", "task", third.ID, map[string]any{"due": "2026-11-19"})
	got := asked(a.Chat)
	if len(got) != 1 || !strings.Contains(got[0], "Make “Put the bins out” come back every Thursday on its own?") || !strings.Contains(got[0], "You have made this task 3 times, a week apart.") {
		t.Fatalf("the third is offered its repeat, with why: %q", got)
	}
	if err := a.Chat.Accept(a.Chat.Proposals()[0].ID); err != nil {
		t.Fatal(err)
	}
	if now, _ := a.Store.Get("task", third.ID); now.Fields["repeat"] != "FREQ=WEEKLY;BYDAY=TH" {
		t.Errorf("yes puts the repeat on the last one: %v", now.Fields["repeat"])
	}
	if e := newestEntry(t, a.Store); !a.Records.Undoable(e) {
		t.Error("and it can be undone")
	}
	written(t, a.Store, "created", "task", "", map[string]any{"title": "Put the bins out", "due": "2026-11-26"})
	if got := asked(a.Chat); len(got) != 0 {
		t.Errorf("asked once only: %q", got)
	}
	for _, due := range []string{"2026-11-02", "2026-11-05", "2026-11-19"} {
		written(t, a.Store, "created", "task", "", map[string]any{"title": "Buy milk", "due": due})
	}
	if got := asked(a.Chat); len(got) != 0 {
		t.Errorf("what has no rhythm is not offered one: %q", got)
	}
}

// A tag the owner gives three emails themselves is offered as an action
// that tags the new ones; yes makes it, checked against their choices.
// What the assistant tagged is not counted, and nor is someone let in.
func TestATagGivenByHandAgainIsOfferedForNewOnes(t *testing.T) {
	t.Parallel()
	a, _ := newApp(t)
	a.Automate.StartWorker()
	a.Automate.Model = func() llm.Provider { return &scripted{} }
	var ids []string
	for i := 0; i < 5; i++ {
		rec, _ := a.Store.Create("email", map[string]any{"subject": fmt.Sprint("Newsletter ", i), "from": "school@example.com"})
		ids = append(ids, rec.ID)
	}
	tag := func(who records.Who, id string) {
		t.Helper()
		if _, _, err := records.WriteAs(a.Store, who, "updated", "email", id, map[string]any{"tags": []string{"school"}}); err != nil {
			t.Fatal(err)
		}
	}
	tag(records.Who{Actor: "human"}, ids[0])
	tag(records.Who{Actor: "human"}, ids[1])
	tag(records.Who{Actor: "assistant"}, ids[2])
	tag(records.Who{Actor: "human", By: "Bob"}, ids[3])
	if got := asked(a.Chat); len(got) != 0 {
		t.Fatalf("only the owner's own tagging counts: %q", got)
	}
	tag(records.Who{Actor: "human"}, ids[4])
	got := asked(a.Chat)
	if len(got) != 1 || !strings.Contains(got[0], "Tag new emails “school” for you, when it fits?") || !strings.Contains(got[0], "You have given 3 emails that tag yourself in the last two weeks.") {
		t.Fatalf("the third by hand is offered, with why: %q", got)
	}
	if err := a.Chat.Accept(a.Chat.Proposals()[0].ID); err != nil {
		t.Fatal(err)
	}
	actions, _ := a.Store.List(records.ActionType, store.ListOptions{})
	if len(actions) != 1 || actions[0].Fields["kind"] != "classify" || actions[0].Fields["what"] != "email" || actions[0].Fields["when"] != "added" || actions[0].Fields["check"] != true || fmt.Sprint(actions[0].Fields["tags"]) != "[school]" {
		t.Fatalf("yes makes the action that tags new ones: %v", actions)
	}
}

// A task the owner moves to a later day three times is offered to be kept
// with no day; yes takes the day off and leaves the task. While another
// question waits nothing is offered, and it is the next time.
func TestATaskPutOffAgainIsOfferedNoDay(t *testing.T) {
	t.Parallel()
	a, _ := newApp(t)
	a.Automate.StartWorker()
	task := written(t, a.Store, "created", "task", "", map[string]any{"title": "Call the dentist", "due": "2026-11-02"})
	move := func(due string) {
		t.Helper()
		written(t, a.Store, "updated", "task", task.ID, map[string]any{"due": due})
	}
	move("2026-11-04")
	move("2026-11-03") // earlier is not putting off
	move("2026-11-09")
	if got := asked(a.Chat); len(got) != 0 {
		t.Fatalf("twice later is not yet a habit: %q", got)
	}
	other, _ := a.Store.Create(records.ProposalType, map[string]any{"summary": "Add a chart?", "state": "pending", "action": map[string]any{"tool": "add_component", "component": "chart"}})
	move("2026-11-16")
	if got := asked(a.Chat); len(got) != 1 {
		t.Fatalf("nothing is offered on top of a question that waits: %q", got)
	}
	a.Chat.Dismiss(other.ID)
	move("2026-11-23")
	got := asked(a.Chat)
	if len(got) != 1 || !strings.Contains(got[0], "Keep “Call the dentist” with no day?") || !strings.Contains(got[0], "You have moved it to a later day 4 times. It would stay in your tasks, with no day and no longer late.") {
		t.Fatalf("it is offered once nothing else waits, with why: %q", got)
	}
	if err := a.Chat.Accept(a.Chat.Proposals()[0].ID); err != nil {
		t.Fatal(err)
	}
	if now, err := a.Store.Get("task", task.ID); err != nil || now.Fields["due"] != nil && now.Fields["due"] != "" {
		t.Errorf("yes keeps the task, with no day: %v %v", now, err)
	}
}
