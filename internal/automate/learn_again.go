package automate

import (
	"fmt"
	"strings"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/schema"
	"github.com/tristanlawrenceguy/sameway/internal/when"
)

// putOffWithin is how far back moving a thing later is counted.
const putOffWithin = 60 * 24 * time.Hour

// putOffAgain counts the person moving a record to a later day, and the
// third time offers to keep it with no day: still there, no longer late,
// as Today offers for what is long late (agenda/today_letgo.go). What
// comes back on its own moves by itself, and what must have a day keeps
// it.
func (s *Service) putOffAgain(t *schema.Type, op records.Op) {
	day := t.DayField()
	f, ok := t.Field(day)
	if !ok || f.Required || t.Title == "" {
		return
	}
	was, wasOK := dayOf(op.Before[day], s.Now())
	now, nowOK := dayOf(op.After[day], s.Now())
	if !wasOK || !nowOK || daysBetween(was, now) < 1 {
		return
	}
	rec, err := s.Store.Get(t.Name, op.ID)
	if err != nil {
		return
	}
	if name := repeatField(t); name != "" && fmt.Sprint(rec.Fields[name]) != "" {
		return
	}
	if d := t.DoneField(); d != nil && rec.Fields[d.Name] == true {
		return
	}
	key := "later:" + t.Name + ":" + op.ID
	n := s.timesWithin("use:"+key, putOffWithin)
	if n < learnAfter {
		return
	}
	title := strings.TrimSpace(fmt.Sprint(rec.Fields[t.Title]))
	s.offerOnce(key, Question{
		Ask:    fmt.Sprintf("Keep “%s” with no day?", title),
		Detail: fmt.Sprintf("You have moved it to a later day %d times. It would stay in your %s, with no day and no longer late.", n, strings.ToLower(schema.Plural(t.Name))),
		Yes:    "Keep it, with no day", No: "Not now",
	}, map[string]any{"tool": "update_record", "type": t.Name, "id": op.ID, "fields": map[string]any{day: nil}})
}

// dayOf is a day field's value as a time.
func dayOf(v any, now time.Time) (time.Time, bool) {
	s, _ := v.(string)
	at, _, ok := when.Parse(s, now)
	return at, ok && s != ""
}

// rhythm is how often days come round, as a repeat is said (every
// Thursday) and as the reason says it (a week apart), when each is the
// same time after the one before: a day, a week, two weeks, or the same
// day of each month. Anything else has no rhythm, and is "".
func rhythm(days []time.Time) (repeat, apart string) {
	if len(days) < 2 {
		return "", ""
	}
	last := days[len(days)-1]
	gap := daysBetween(days[0], days[1])
	monthly := true
	for i := 1; i < len(days); i++ {
		if daysBetween(days[i-1], days[i]) != gap {
			gap = -1
		}
		y, m, _ := days[i-1].AddDate(0, 1, 0).Date()
		if ty, tm, _ := days[i].Date(); days[i].Day() != days[0].Day() || ty != y || tm != m {
			monthly = false
		}
	}
	switch {
	case gap == 1:
		return "every day", "a day apart"
	case gap == 7:
		return "every " + last.Weekday().String(), "a week apart"
	case gap == 14:
		return "every 2 weeks", "two weeks apart"
	case monthly && last.Day() <= 28: // a 31st is not in every month
		return fmt.Sprintf("every month on the %d", last.Day()), "a month apart"
	}
	return "", ""
}

// daysBetween is the days from one day to a later one, by the calendar,
// so a clock change in between does not make a week six days.
func daysBetween(a, b time.Time) int {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	from := time.Date(ay, am, ad, 0, 0, 0, 0, time.UTC)
	to := time.Date(by, bm, bd, 0, 0, 0, 0, time.UTC)
	return int(to.Sub(from).Hours() / 24)
}
