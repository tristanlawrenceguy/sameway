package server

import (
	"errors"
	"html/template"
	"net/http"
	"strings"

	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/ui"
)

// Help is one page, in the same place on every page (the footer), that
// says how Sameway works in plain words and lets a person make it easier
// to use without asking the assistant: when the assistant is down, or is
// the thing that is hard to use, help must still be there.

// comfort are the settings a person may change here, each with what its
// values are called on the page.
var comfort = []struct {
	key, heading string
	values       [][2]string
}{
	{"ui.text", "Size of the words", [][2]string{{"normal", "Normal"}, {"large", "Large"}, {"larger", "Larger"}}},
	{"ui.spacing", "Room between lines and words", [][2]string{{"normal", "Normal"}, {"wide", "Wide"}}},
	{"ui.pace", "How changes arrive on the page", [][2]string{{"calm", "Calmly"}, {"quick", "Quickly"}, {"still", "All at once"}}},
	{"ui.controls", "Buttons on each item", [][2]string{{"auto", "Hover"}, {"visible", "Always show"}}},
	{"ui.alike", "Records that look alike", [][2]string{{"shown", "Always show"}, {"quiet", "Hover"}}},
	{"ui.clock", "Times of day", [][2]string{{"12", "12-hour, like 5:30pm"}, {"24", "24-hour, like 17:30"}}},
}

func (s *Server) helpPage(w http.ResponseWriter, r *http.Request) {
	var b strings.Builder
	b.WriteString(`<section class="sw-stack" aria-labelledby="help-ask"><h2 id="help-ask">Asking the assistant</h2>
<p>Type what you want in the message box and press Enter; Shift and Enter starts a new line. The assistant makes your notes, tasks and pages, and answers questions about them. When it wants to do something that cannot be undone, such as sending something to a website, it asks you first.</p>
<p>Tell it what you need, in your own words: "I use a screen reader", "keep things simple", "larger text please". It remembers.</p></section>`)
	b.WriteString(s.limitsSection(records.VisitorOf(r.Context()).Owner())) // limits.go
	b.WriteString(`<section class="sw-stack" aria-labelledby="help-hand"><h2 id="help-hand">Doing things yourself</h2>
<p>Every list has a button to add one, such as Add a note. On anything you made, Edit changes it where it is, and Save keeps the change. Escape or Cancel leaves it as it was.</p>
<p>After you do something, a message at the top of the page says what happened.</p>
<p>Ready-made pages for a job (a job search, clients, a budget, a house move and more) are a press away in <a class="sw-link" href="/templates">Templates</a>.</p>
<p>Your conversations with ChatGPT or Claude, and tasks and notes in another app (Todoist, Google Tasks or Keep, Evernote, Notion, Obsidian), come in from <a class="sw-link" href="/bring">Bring your things</a>.</p>
<p>A calendar in Google, Outlook or iCloud is kept in step from <a class="sw-link" href="/calendars">Calendars</a>.</p>
<p>Your assistant is in Telegram too, and anyone can ask you there, from <a class="sw-link" href="/telegram">Telegram</a>.</p>
<p>It can answer your phone number, from <a class="sw-link" href="/calls">Calls</a>.</p>

<p>Links to pay you, through your own Stripe account, from <a class="sw-link" href="/payments">Payments</a>.</p></section>`)
	if !s.app.Phone() {
		b.WriteString(appSection) // app_install.go: on a phone it is an app already
	}
	if records.VisitorOf(r.Context()).Owner() {
		b.WriteString(s.feedbackSection()) // feedback.go
		b.WriteString(s.jobsSection())     // jobs_page.go
	}
	b.WriteString(`<section class="sw-stack" aria-labelledby="help-undo"><h2 id="help-undo">Taking things back</h2>
<p>Almost everything can be undone: the message after a change has an Undo button, and <a class="sw-link" href="/activity">Activity</a> lists every change with its own Undo. A deleted workspace goes to the trash, and <a class="sw-link" href="/workspaces">Workspaces</a> can bring it back.</p></section>`)
	b.WriteString(`<section class="sw-stack" aria-labelledby="help-keys"><h2 id="help-keys">Keyboard</h2><ul>
<li>Tab and Shift+Tab move between things; the first Tab on a page offers a way straight to the main part.</li>
<li>Enter sends a message; Shift+Enter starts a new line.</li>
<li>In the formatting buttons above a text, the arrow keys move between them.</li>
<li>Escape leaves an edit without saving.</li></ul></section>`)
	b.WriteString(`<section class="sw-stack" aria-labelledby="help-comfort"><h2 id="help-comfort">Making Sameway easier to use</h2>`)
	for _, c := range comfort {
		now := s.app.Workspace.Get(c.key)
		if c.key == "ui.clock" && now == "" && s.h24() {
			now = "24" // what the language uses, until chosen
		}
		b.WriteString(`<div class="sw-stack--tight"><h3>` + template.HTMLEscapeString(c.heading) + `</h3><ul class="sw-plain sw-cluster">`)
		for _, v := range c.values {
			current := now == v[0] || (now == "" && v[0] == c.values[0][0])
			// Each says which setting it is for, so two called Normal are
			// told apart by a screen reader (WCAG 2.4.6).
			btn := ui.Button{Label: v[1], Variant: ui.Secondary, Context: ", " + strings.ToLower(c.heading)}
			if current {
				btn.Variant, btn.Context = ui.Primary, ", "+strings.ToLower(c.heading)+", chosen"
			}
			b.WriteString(`<li>` + string(s.form(ui.Form{Action: "/help/set", Hidden: ui.Hidden("key", c.key, "value", v[0]), Button: &btn})) + `</li>`)
		}
		b.WriteString(`</ul></div>`)
	}
	b.WriteString(`</section>`)
	s.page(w, r, "Help", template.HTML(s.app.Here(b.String())), pageOptions{}) // on a phone, this phone
}

// helpSet changes one comfort setting, logged so it can be undone.
func (s *Server) helpSet(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	key, value := r.PostForm.Get("key"), r.PostForm.Get("value")
	name := ""
	for _, c := range comfort {
		if c.key == key {
			for _, v := range c.values {
				if v[0] == value {
					name = strings.ToLower(v[1])
				}
			}
		}
	}
	if name == "" {
		s.failed(w, r, "Not changed", errors.New("that is not something this page changes"), "/help")
		return
	}
	undo, _, err := s.apply(r, records.Change{Action: "set", Component: key, Detail: value}, records.Op{Type: records.SettingOp, ID: key, After: map[string]any{"value": value}})
	if err != nil {
		s.failed(w, r, "Not changed", err, "/help")
		return
	}
	s.tellAt(w, r, outcome{Title: "Changed", Text: "Now: " + name + ".", Undo: undo}, "/help")
}
