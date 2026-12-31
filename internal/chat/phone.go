package chat

import (
	"strings"

	"github.com/tristanlawrenceguy/sameway/internal/llm"
)

// Sameway as an app on the person's phone (android/) is the same program
// with less around it. The assistant is told what is not there, so it
// offers what works and says where it is.

const phonePrompt = "\n\nSameway is running on the person's phone or tablet, as an app, not on a computer. Say this phone, never this computer. " +
	"There is no Claude Code, Ollama or other program here to connect, no model on the device, and no speech-to-text: the assistant's model is reached with a key from Anthropic or OpenRouter. " +
	"A recording is added as a file, and written down by hand or on a computer. Do not offer to open it on their phone: it is already there."

// onPhoneAlready is why a setting is not made from a phone, or "" when
// it may be: one that puts the workspace on the person's other devices
// or the internet goes through Tailscale, which the app leaves out, and
// one that answers the Wi-Fi is for a computer a phone pairs with.
func (s *Service) onPhoneAlready(key, value string) string {
	if !s.OnPhone || value == "" || value == "off" {
		return ""
	}
	switch {
	case key == "tailnet.name" || key == "tailnet.peers":
		return "this Sameway is already on the person's phone, as an app, and the app cannot join Tailscale itself. To have the same workspace on a computer too, run Sameway there; tell them that, and do not try again"
	case strings.HasPrefix(key, "publish."):
		return "publishing to the internet goes through Tailscale, which Sameway on a phone leaves out, so nothing can be published from here. Sameway on a computer can; tell them that, and do not try again"
	case key == "server.lan":
		return "answering other devices on the Wi-Fi is for Sameway on a computer, which a phone pairs with; this Sameway is on the phone itself. Tell them that, and do not try again"
	}
	return ""
}

// notOnPhone is an op's Offered for what needs a computer: a program to
// write a recording down, the person's folders to look in, other
// workspaces beside this one. On a phone the assistant is not given it.
func notOnPhone(s *Service, _ *llm.Tool) bool { return !s.OnPhone }

// herePhone says a question's words as they are true on a phone. It is
// for a setting's question, whose words are the program's own.
var herePhone = strings.NewReplacer("this computer", "this phone", "This computer", "This phone")

func (s *Service) hereQuestion(q question) question {
	if !s.OnPhone {
		return q
	}
	return question{herePhone.Replace(q.ask), herePhone.Replace(q.detail), herePhone.Replace(q.yes), herePhone.Replace(q.no)}
}
