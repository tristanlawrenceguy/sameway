package server_test

import (
	"strings"
	"testing"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/app"
	"github.com/tristanlawrenceguy/sameway/internal/server"
	"github.com/tristanlawrenceguy/sameway/internal/when"
)

// A reminder's kind field is labelled Kind, not Type: a timer's detail page
// shows <dt>Kind</dt><dd>Timer</dd>, while an alarm (Unchosen default) says
// nothing of it. No other record type picks up this label change.
func TestReminderDetailShowsKindNotType(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 10, 7, 23, 45, 0, 0, time.Local)
	a, h := newAppWith(t, app.Options{Clock: func() time.Time { return now }})

	alarm, _ := a.Store.Create(server.ReminderType, map[string]any{
		"title": "Wake up", "at": when.Store(now.AddDate(0, 0, 1), false), "kind": "alarm",
	})
	timer, _ := a.Store.Create(server.ReminderType, map[string]any{
		"title": "Boil the kettle", "at": when.Store(now.AddDate(0, 0, 2), false), "kind": "timer",
	})

	// The timer chose its kind: detail page shows <dt>Kind</dt><dd>Timer</dd>,
	// never <dt>Type</dt>. (Acceptance 1 & 3)
	timerPage := get(t, h, "/t/reminder/"+timer.ID).Body.String()
	if !strings.Contains(timerPage, `<dt>Kind</dt>`) {
		t.Errorf("timer reminder detail should show <dt>Kind</dt>\n%s", truncate(timerPage))
	}
	if strings.Contains(timerPage, `<dt>Type</dt>`) {
		t.Errorf("timer reminder detail must not show <dt>Type</dt>; found in:\n%s", truncate(timerPage))
	}

	// The alarm has the Unchosen default: no kind/type line at all. (Acceptance 1)
	alarmPage := get(t, h, "/t/reminder/"+alarm.ID).Body.String()
	if strings.Contains(alarmPage, `<dt>Kind</dt>`) {
		t.Errorf("alarm reminder detail should not show <dt>Kind</dt>\n%s", truncate(alarmPage))
	}
	if strings.Contains(alarmPage, `<dt>Type</dt>`) {
		t.Errorf("alarm reminder detail must not show <dt>Type</dt>\n%s", truncate(alarmPage))
	}

	// Other record types are unaffected. (Acceptance 3)
	for _, path := range []string{"/t/task", "/t/entry", "/t/project"} {
		page := get(t, h, path).Body.String()
		if strings.Contains(page, `<dt>Type</dt>`) || strings.Contains(page, `<dt>Kind</dt>`) {
			t.Errorf("%s should not show <dt>Type</dt> or <dt>Kind</dt>\n%s", path, truncate(page))
		}
	}

	// Enum values still render as human display names. (Acceptance 2)
	if !strings.Contains(timerPage, "Timer") {
		t.Errorf("timer reminder should display \"Timer\" as the kind value\n%s", truncate(timerPage))
	}
	if !strings.Contains(alarmPage, "Alarm") {
		t.Errorf("alarm reminder should display \"Alarm\" as the kind value\n%s", truncate(alarmPage))
	}
}
