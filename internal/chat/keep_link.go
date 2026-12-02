package chat

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/tristanlawrenceguy/sameway/internal/llm"
	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/trim"
)

// The assistant keeps the file at a web address the person gave: a song
// they bought, a recording, a PDF. Asking a site for an address tells
// that site the address, and an address can carry anything, so it is put
// to the person first, whole, in Sameway's words; their yes fetches it.
// The file is kept as it is, in the background (server/media/link.go).

var keepLinkOp = Op{Title: "Keep a file from a web address",
	Traits: Traits{OpenWorld: true},
	Doing:  saying("Fetching a file"),
	Asks: func(s *Service, _ toolArgs, call llm.ToolCall) (toolResult, bool) {
		link, host, err := linkOf(call.Args)
		if err != nil {
			return fail("%v", err), true
		}
		return s.ask(question{"Download the file at this address?",
			fmt.Sprintf("%s\n\nSameway would ask %s for it and keep it in your files, as it is. It can be deleted afterwards; that %s was asked for it cannot be taken back.", link, host, host),
			"Download it", "Don't"},
			map[string]any{"tool": "keep_link", "url": link}), true
	},
	Run: func(s *Service, _ toolArgs, call llm.ToolCall) toolResult {
		link, host, err := linkOf(call.Args)
		if err != nil {
			return fail("%v", err)
		}
		if s.KeepLink == nil { // where a model runs its tools, not the workspace's server
			return fail("not kept: the person's yes on the question fetches it; ask them to press Download it")
		}
		name, err := s.KeepLink(link)
		if err != nil {
			return fail("not kept: %v", err)
		}
		return toolResult{text: name + " is arriving from " + host + " and will be in the person's files (find_records on file) once it is whole; the activity log says if it could not be. Nothing to do until then.",
			change: &records.Change{Action: "asked for", Detail: trim.Line(name+" from "+host, 120)}}
	},
	Offered: has(records.FileType),
	Tool: llm.Tool{Name: "keep_link",
		Description: "Keep the file at a web address in the person's files, as it is: music they bought, a recording, a PDF. Only an address the person gave, and one that is the file itself, not a page about it. The person is asked first, shown the address.",
		Schema: obj(map[string]any{
			"url": map[string]any{"type": "string", "description": "The file's address, starting with https:// or http://."},
		}, "url")}}

// linkOf is the address a keep_link call names, and its site.
func linkOf(raw json.RawMessage) (link, host string, err error) {
	var a struct {
		URL string `json:"url"`
	}
	json.Unmarshal(raw, &a)
	u, perr := url.Parse(strings.TrimSpace(a.URL))
	if perr != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
		return "", "", fmt.Errorf("url %q is not a web address: it starts with https:// or http://", a.URL)
	}
	return u.String(), u.Hostname(), nil
}
