package server

import (
	"html/template"
	"strings"

	"github.com/tristanlawrenceguy/sameway/internal/chat"
	"github.com/tristanlawrenceguy/sameway/internal/llm"
	"github.com/tristanlawrenceguy/sameway/internal/server/connect"
	"github.com/tristanlawrenceguy/sameway/internal/speech"
	"github.com/tristanlawrenceguy/sameway/internal/ui"
)

// What this computer and its model cannot do is said before a person
// finds out by trying: a picture sent to a model that cannot see, a
// recording with no speech-to-text to write it down. Each line says what
// happens instead, and what would do it.

// limitsSection is the help page's account of them.
func (s *Server) limitsSection(owner bool) string {
	var b strings.Builder
	b.WriteString(`<section class="sw-stack" aria-labelledby="help-limits"><h2 id="help-limits">What this computer can do</h2><ul class="sw-limits">`)
	line := func(text string) { b.WriteString("<li>" + text + "</li>") }

	if p := s.app.Chat.Provider; p == nil || s.app.Chat.ProviderErr != nil {
		line("The assistant has no model to answer with yet; Connect a model on the chat page.")
	} else {
		model := template.HTMLEscapeString(llm.Words(p))
		switch sees, known := chat.Sees(p.Name()); {
		case !known:
			line("Pictures: the assistant's model, " + model + ", has not been sent one yet. If it cannot see them it says so, and answers from a picture's description.")
		case sees:
			line("Pictures: the assistant's model, " + model + ", sees them. It can describe one for you to check.")
		default:
			can := "Claude, or llava or qwen2.5-vl on this computer"
			if s.app.Phone() {
				can = "Claude" // no model runs on a phone
			}
			line("Pictures: the assistant's model, " + model + ", cannot see them, so it answers from a picture's description. A model that sees pictures (" + can + ") would read them.")
		}
	}

	s.recordingLimits(owner, line)
	// On a phone there is no bookmarks bar to save from, and no Claude
	// Desktop or Cursor beside Sameway to connect.
	if !s.app.Phone() {
		line(`Saving from elsewhere: a page, a photo or a few words, from your browser's bookmarks bar or your phone's Share menu, with <a class="sw-link" href="/share">Save to Sameway</a>.`)
	}
	if owner {
		line(s.phoneLine())      // phone.go
		line(s.inbox.MailLine()) // inbox/mail_in.go
		if !s.app.Phone() {
			line(connect.AppsLine()) // apps_page.go
		}
		if l := s.meaningLine(); l != "" { // search_meaning.go
			line(l)
		}
		line(s.zoneLine())                 // zone.go
		line(s.agenda.BriefLine())         // agenda/brief.go
		line(s.agenda.ReviewLine())        // agenda/review_day.go
		lines, setup := s.media.AppLines() // meeting_fetch_help.go
		for _, l := range lines {
			line(l)
		}
		if len(setup) > 0 {
			inner := "<ul>"
			for _, l := range setup {
				inner += "<li>" + l + "</li>"
			}
			if body, err := s.app.Registry.RenderSlot("disclosure", map[string]any{"label": "Transcripts from Teams or Zoom"}, template.HTML(inner+"</ul>")); err == nil {
				line(string(body))
			}
		}
	}
	b.WriteString(`</ul></section>`)
	return s.app.Here(b.String()) // on a phone, What this phone can do
}

// recordingLimits says whether a recording added is written down here,
// and who spoke, and what would do it. A phone writes none down: that is
// a program of its own beside Sameway, which a phone app does not have.
func (s *Server) recordingLimits(owner bool, line func(string)) {
	if s.app.Phone() {
		line("Recordings: a recording you add is kept and played, and keeps a transcript when one is written by hand. Writing one down from its sound is done on a computer, not on a phone.")
		return
	}
	switch {
	case s.media.SpeechKit().Ready():
		line("Recordings: speech-to-text is on this computer, so a recording you add is written down.")
		switch {
		case s.media.Speakers().Ready():
			line("Speakers: told apart in a recording written down whole, as Speaker 1, Speaker 2; edit the text to name them. A call recorded with this computer's sound says you and them instead.")
		case owner:
			line(`Speakers: not told apart yet, so a transcript says who spoke only for a call recorded with this computer's sound. Telling them apart is a ` + sizeWords(speech.SpeakersSize()) + ` download, and recordings never leave this computer. ` +
				string(s.form(ui.Form{Action: "/speech/speakers/get", Button: &ui.Button{Label: "Get speaker separation", Variant: ui.Secondary}})))
		}
	case !speech.Supported() && !s.media.SpeechGiven():
		line("Recordings: there is no speech-to-text for this kind of computer, so a recording keeps a transcript only when one is written by hand.")
	case owner:
		line(`Recordings: speech-to-text is not on this computer yet, so a recording keeps a transcript only when one is written by hand. Getting it is a ` + sizeWords(speech.DownloadSize()) + ` download. ` +
			string(s.form(ui.Form{Action: "/speech/get", Button: &ui.Button{Label: "Get speech-to-text", Variant: ui.Secondary}})))
	default:
		line("Recordings: speech-to-text is not on this computer yet, so a recording keeps a transcript only when one is written by hand. The owner can get it.")
	}
}
