package server

import (
	"fmt"
	"html/template"
	"strings"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/runner"
	"github.com/tristanlawrenceguy/sameway/internal/when"
)

// What Sameway does in the background (internal/runner) is the owner's to
// see, on Help: each job, how often, when it last ran and how that went,
// and when it runs next, in words. An agent reads the same from
// GET /api/jobs.

// jobsSection is the help page's account of the background work, for the
// owner. With nothing running (a test, a command), it is left out.
func (s *Server) jobsSection() string {
	all := s.app.Jobs.Status()
	if len(all) == 0 {
		return ""
	}
	now := s.now()
	var b strings.Builder
	b.WriteString(`<section class="sw-stack" aria-labelledby="help-jobs"><h2 id="help-jobs">Work in the background</h2>
<p>What Sameway does on its own while it runs, whether or not a page is open.</p><ul class="sw-limits">`)
	var waiting []string
	for _, st := range all {
		if st.Waiting {
			waiting = append(waiting, st.Name)
			continue
		}
		b.WriteString("<li>" + template.HTMLEscapeString(s.jobWords(st, now)) + "</li>")
	}
	b.WriteString(`</ul>`)
	// What is not set up has nothing to do: named, in one line, not
	// thirty that all say they went well.
	if len(waiting) > 0 {
		b.WriteString(`<p class="sw-muted">` + template.HTMLEscapeString(waitingWords(waiting)) + `</p>`)
	}
	b.WriteString(`</section>`)
	return b.String()
}

// waitingWords names the jobs with nothing to do until what they are for
// is set up: "3 more start once what they are for is set up: A; B; C."
func waitingWords(names []string) string {
	lead := fmt.Sprintf("%d more start", len(names))
	if len(names) == 1 {
		lead = "1 more starts"
	}
	return lead + " once what they are for is set up: " + strings.Join(names, "; ") + "."
}

// hasStripe says whether the person's Stripe account is connected.
func (s *Server) hasStripe() bool {
	return s.app.Chat.StripeKey != nil && s.app.Chat.StripeKey() != ""
}

// jobWords is one job in a sentence or three: "Reminders ring: every 5
// seconds. Last ran today at 2:05pm, and went well. Next today at 2:05pm."
func (s *Server) jobWords(st runner.Status, now time.Time) string {
	h24 := s.h24()
	says := st.Name + ": "
	worker := st.Every == 0 && !st.Scheduled
	switch {
	case st.Every > 0:
		says += "every " + everyWords(st.Every) + "."
	case st.Scheduled:
		says += "at the time set for it, if one is."
	default:
		says += "runs all the time."
	}
	switch {
	case st.LastRun.IsZero():
		says += " Not run yet."
	case worker:
		says += " Started " + lower(when.Ago(st.LastRun, now, h24)) + "."
	case st.Running:
		says += " Running now, since " + lower(when.Ago(st.LastRun, now, h24)) + "."
	default:
		says += " Last ran " + lower(when.Ago(st.LastRun, now, h24))
		if st.LastErr == "" {
			says += ", and went well."
		} else {
			says += ", and went wrong: " + strings.TrimSuffix(st.LastErr, ".") + "."
		}
	}
	if !st.NextRun.IsZero() && !st.Running {
		says += " Next " + lower(when.At(st.NextRun, now, h24)) + "."
	}
	return says
}

// everyWords is an interval as said: "5 seconds", "minute", "hour".
func everyWords(d time.Duration) string {
	for _, u := range []struct {
		d    time.Duration
		name string
	}{{24 * time.Hour, "day"}, {time.Hour, "hour"}, {time.Minute, "minute"}, {time.Second, "second"}} {
		if d >= u.d && d%u.d == 0 {
			if n := int(d / u.d); n > 1 {
				return fmt.Sprintf("%d %ss", n, u.name)
			}
			return u.name
		}
	}
	return d.String()
}

// lower starts words that begin a sentence elsewhere ("Today at 2pm")
// in the middle of one.
func lower(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}
