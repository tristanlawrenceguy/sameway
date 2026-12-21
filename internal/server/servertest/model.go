package servertest

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"

	"github.com/tristanlawrenceguy/sameway/internal/llm"
)

// Scripted is a model that answers with Steps in order, then "ok", and
// keeps each request it was sent in Seen: a turn played without a model.
type Scripted struct {
	Steps []*llm.Response
	Seen  []llm.Request
}

func (s *Scripted) Name() string { return "scripted" }

func (s *Scripted) Complete(_ context.Context, req llm.Request) (*llm.Response, error) {
	s.Seen = append(s.Seen, req)
	if len(s.Steps) == 0 {
		return &llm.Response{Text: "ok"}, nil
	}
	next := s.Steps[0]
	s.Steps = s.Steps[1:]
	return next, nil
}

// ToolCall is a model's reply that calls one tool with args.
func ToolCall(name string, args map[string]any) *llm.Response {
	raw, _ := json.Marshal(args)
	return &llm.Response{ToolCalls: []llm.ToolCall{{ID: "call", Name: name, Args: raw}}}
}

// Served reaches a handler in this process as the network would: an
// http.Client's transport that asks H, so nothing listens anywhere.
type Served struct{ H http.Handler }

func (s Served) RoundTrip(r *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	s.H.ServeHTTP(rec, r)
	return rec.Result(), nil
}
