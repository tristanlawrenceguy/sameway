package records

import (
	"strings"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/schema"
	"github.com/tristanlawrenceguy/sameway/internal/store"
	"github.com/tristanlawrenceguy/sameway/internal/when"
)

// A record's day at a glance (design/foundations/glance.md): named by its
// field, said as a day a person plans by, late said in words, and kept in
// a <time> with its value and, when the words leave the date out, the date
// in full for a pointer.

// dayGlance is a record's first day as a person reads it. done is whether
// it is ticked.
func dayGlance(t *schema.Type, rec *store.Record, done bool, now time.Time, h24 bool) (Fact, bool) {
	for _, f := range t.Shown() {
		v, _ := rec.Fields[f.Name].(string)
		if f.Type != "datetime" || v == "" {
			continue
		}
		words := when.Relative(v, now, h24)
		text, tone, class := words, "info", "sw-when"
		name := dayName(f)
		if name != "" {
			text = name + " " + afterLabel(words)
		}
		passed := dayPassed(v, now)
		// For reminders, use human-readable labels on their at field.
		if t.Name == "reminder" && f.Name == "at" {
			if passed {
				name = "" // past: no prefix needed; state badge says "Last triggered"
				text = afterLabel(words)
			} else {
				name = "Next trigger"
				text = name + " " + afterLabel(words)
			}
		}
		switch {
		case passed && t.DoneField() != nil && !done:
			// Late is said in words, not only in amber (WCAG 1.4.1). A row
			// keeps its short day with per-row glance text saying it.
			text, tone, class = "Overdue, "+afterLabel(words), "warning", class+" sw-when--past"
			if name != "" {
				text = "Overdue, " + lowerName(name) + " " + afterLabel(words)
			}
		case passed:
			tone = "neutral"
		case strings.HasPrefix(words, "Today") && !done:
			class += " sw-when--today"
		}
		full := ""
		if when.LeavesDateOut(words) {
			full = when.Full(v, now.Location(), h24)
		}
		return Fact{Kind: "day", Field: f.Name, Text: text, Tone: tone, Short: words, Class: class, When: when.Machine(v), Full: full}, true
	}
	return Fact{}, false
}

// dayPassed is whether a stored day or moment is before now: a moment once
// its time has gone, a day once the reader's today is after it.
func dayPassed(v string, now time.Time) bool {
	ts, err := time.Parse(time.RFC3339, v)
	if err != nil {
		// try as 2006-01-02 (a bare date without the T00:00:00Z suffix)
		d, dErr := time.ParseInLocation("2006-01-02", v, now.Location())
		if dErr != nil {
			return false
		}
		return d.Format("2006-01-02") < now.Format("2006-01-02")
	}
	if when.IsDay(v) {
		return ts.UTC().Format("2006-01-02") < now.Format("2006-01-02")
	}
	return ts.Before(now)
}

// dayName is what a day is called before it, its field's label: Due,
// Starts, Goal by. A field called at or on is said by its words already
// (Today at 2pm), and is not named.
func dayName(f schema.Field) string { return DayName(f) }

// DayName is dayName, for what tells two records apart (blocks/apart.go).
func DayName(f schema.Field) string {
	name := f.Display()
	switch strings.ToLower(name) {
	case "at", "on", "when", "date", "day", "time":
		return ""
	}
	return name
}

// lowerName lowers the first letter of what a day is called, after
// Overdue: Overdue, due Fri 2 Oct.
func lowerName(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

// afterLabel lowers a phrase's first letter where it follows a label:
// Due tomorrow, not Due Tomorrow. A month or a day's name stays as it is.
func afterLabel(s string) string {
	for _, w := range []string{"Today", "Tomorrow", "Yesterday"} {
		if strings.HasPrefix(s, w) {
			return strings.ToLower(s[:1]) + s[1:]
		}
	}
	return s
}
