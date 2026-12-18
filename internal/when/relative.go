package when

import (
	"fmt"
	"strings"
	"time"
)

// How a day or a moment is said to a person, everywhere: one set of words,
// so a task is not "In 4 days at 2:00pm" in its list, "Fri 9 Oct 2026,
// 14:00" in its fields and "Due Friday" to the assistant. The rules are
// design/foundations/glance.md's:
//
//   - A day planned for (due, starts, rings) is said as a day a person
//     plans by: Today, Tomorrow, Yesterday, else its weekday and date,
//     "Fri 9 Oct", with the year only when it is not this one. "In 4
//     days" makes a person count, and goes wrong on a page left open.
//   - When something happened (made, changed) is said as how long ago,
//     while that is short: "Today at 2pm", "3 days ago", then its date.
//   - A time of day is the person's clock (Clock): "2pm", "5:30pm",
//     "midday", "midnight"; or "14:00" on the 24-hour clock.
//   - Day, month, year, in that order, the month a word, no commas.

// Whether a time of day is said on the 24-hour clock is the reader's, so
// it is passed in (h24), never kept here: two workspaces open in one
// program, or two tests at once, each say times on their own person's
// clock. An app works it out with TwentyFour from its settings.

// TwentyFour is whether a person who chose clock ("12", "24" or nothing)
// and writes in language reads times on the 24-hour clock: what they
// chose, else what their language uses (CLDR's hour cycles). English is
// said the GOV.UK way, 5:30pm, whatever the region.
func TwentyFour(clock, language string) bool {
	switch clock {
	case "12":
		return false
	case "24":
		return true
	}
	lang := strings.ToLower(strings.SplitN(strings.ReplaceAll(language, "_", "-"), "-", 2)[0])
	return !twelve[lang]
}

// twelve are the languages whose clock is the 12-hour one.
var twelve = map[string]bool{"": true, "en": true, "hi": true, "bn": true, "ur": true, "ar": true, "ko": true, "fil": true, "tl": true, "ml": true, "ta": true, "te": true, "mr": true, "gu": true, "pa": true}

// Clock is a time of day as a person says it: "2pm", "5:30pm", "midday",
// "midnight" (GOV.UK's style: never 12pm, never 14:00hrs), or "14:00" and
// "09:30" on the 24-hour clock.
func Clock(t time.Time, h24 bool) string {
	h, m := t.Hour(), t.Minute()
	if h24 {
		return fmt.Sprintf("%02d:%02d", h, m)
	}
	switch {
	case h == 0 && m == 0:
		return "midnight"
	case h == 12 && m == 0:
		return "midday"
	}
	half := "am"
	if h >= 12 {
		half = "pm"
	}
	if h = h % 12; h == 0 {
		h = 12
	}
	if m == 0 {
		return fmt.Sprintf("%d%s", h, half)
	}
	return fmt.Sprintf("%d:%02d%s", h, m, half)
}

// Zone is the time zone of times from first to last, for someone who may
// be anywhere: "Paris time (UTC+1)", by its place and its offset as
// 36-days.js says it to a reader elsewhere; only the offset for a zone
// with no place; only the place when the clocks change in between.
func Zone(first, last time.Time) string {
	_, off := first.Zone()
	_, end := last.Zone()
	changes := end != off
	sign := "+"
	if off < 0 {
		sign, off = "−", -off
	}
	utc := fmt.Sprintf("UTC%s%d", sign, off/3600)
	if m := off % 3600 / 60; m != 0 {
		utc += fmt.Sprintf(":%02d", m)
	}
	name := first.Location().String()
	switch {
	case name == "UTC" || off == 0 && name == "Local":
		return "UTC"
	case name == "Local" || name == "":
		return utc
	}
	place := strings.ReplaceAll(name[strings.LastIndex(name, "/")+1:], "_", " ") + " time"
	if changes {
		return place
	}
	return place + " (" + utc + ")"
}

// Face is the time on a clock's face, always with its minutes: "2:05pm",
// "2:00pm" or "14:05". A face ticks, and "2pm" then "2:01pm" would jump.
func Face(t time.Time, h24 bool) string {
	if h24 {
		return t.Format("15:04")
	}
	return strings.ToLower(t.Format("3:04pm"))
}

// Relative is a stored day or moment planned for, as a person plans by it
// (see above): "Today", "Tomorrow at 2pm", "Fri 9 Oct at 5:30pm",
// "Mon 4 Jan 2027". A moment is said in the reader's zone, the one now
// is in. Anything that is not a stored value comes back as it is.
func Relative(v string, now time.Time, h24 bool) string {
	ts, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return v
	}
	if IsDay(v) {
		return dayWords(ts.UTC(), now)
	}
	return At(ts, now, h24)
}

// At is a moment planned for, in the reader's zone: "Tomorrow at 2pm".
func At(t, now time.Time, h24 bool) string {
	local := t.In(now.Location())
	return dayWords(local, now) + " at " + Clock(local, h24)
}

// Day is a date as a person plans by it: Today, Tomorrow, Yesterday, or
// its weekday and date, with the year when it is not this one.
func Day(d, now time.Time) string { return dayWords(d, now) }

// IsDay is whether a stored value is a whole day rather than a moment.
// Agents store bare dates near midnight UTC (e.g., T00:24:38Z), so any
// timestamp within ±6 hours of midnight UTC counts as a day.
func IsDay(v string) bool {
	ts, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return false
	}
	h := ts.UTC().Hour()
	// Agents store near-midnight UTC dates with small offsets; anything in
	// the midnight-to-5am UTC window counts as a day. T18–T23 and beyond
	// are actual moments in UTC and must show their time.
	return h <= 5
}

func dayWords(d, now time.Time) string {
	switch daysFrom(d, now) {
	case 0:
		return "Today"
	case 1:
		return "Tomorrow"
	case -1:
		return "Yesterday"
	}
	if d.Year() == now.Year() {
		return d.Format("Mon 2 Jan")
	}
	return d.Format("Mon 2 Jan 2006")
}

// daysFrom is how many days d's date is after now's, by the calendar.
func daysFrom(d, now time.Time) int {
	a := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
	b := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	return int(a.Sub(b).Hours() / 24)
}

// Ago is when something happened, said by how long ago while that is
// short: "Today at 2pm", "Yesterday at 9:30am", "3 days ago", then its
// date, "2 Oct", "2 Oct 2025". A time from a clock a little ahead is
// today, not tomorrow.
func Ago(t, now time.Time, h24 bool) string {
	local := t.In(now.Location())
	n := daysFrom(local, now)
	switch {
	case n >= 0:
		return "Today at " + Clock(local, h24)
	case n == -1:
		return "Yesterday at " + Clock(local, h24)
	case n > -7:
		return fmt.Sprintf("%d days ago", -n)
	}
	return Date(local, now)
}

// Full is a stored day or moment in full, for when the words above leave
// the date out (Today, 3 days ago): "Monday 5 October 2026 at 2pm", a
// moment in loc, the reader's zone.
func Full(v string, loc *time.Location, h24 bool) string {
	ts, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return v
	}
	if IsDay(v) {
		return ts.UTC().Format("Monday 2 January 2006")
	}
	ts = ts.In(loc)
	return ts.Format("Monday 2 January 2006") + " at " + Clock(ts, h24)
}

// Machine is a stored value as a <time datetime> holds it: the date alone
// for a day, the moment with its offset otherwise.
func Machine(v string) string {
	ts, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return ""
	}
	if IsDay(v) {
		return ts.UTC().Format("2006-01-02")
	}
	return ts.Format(time.RFC3339)
}

// LeavesDateOut is whether words leave the date out (Today, 3 days
// ago), so the date in full is given beside them for a pointer.
func LeavesDateOut(words string) bool {
	for _, w := range []string{"Today", "Tomorrow", "Yesterday"} {
		if strings.HasPrefix(words, w) {
			return true
		}
	}
	return strings.Contains(words, " ago")
}

// Stored reads a stored value as the reader plans by it: a whole day as
// that date here, never midnight UTC moved into this zone (02:00, or the
// day before west of Greenwich), and a moment in the reader's zone.
func Stored(v string, now time.Time) (t time.Time, day bool, ok bool) {
	if IsDay(v) {
		d, err := time.ParseInLocation("2006-01-02", v[:10], now.Location())
		return d, err == nil, err == nil
	}
	t, day, ok = Parse(v, now)
	return t.In(now.Location()), day, ok
}
