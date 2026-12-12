package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/tristanlawrenceguy/sameway/internal/fold"
	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/store"
)

// canvasValidationError is an error with a specific HTTP status code for
// block query canvas validation: not_found (404) when the tab doesn't exist,
// or unprocessable_entity (422) when a where=canvas clause names a non-empty tab.

type canvasValidationError struct {
	code   string
	msg    string
	status int
}

func (e *canvasValidationError) Error() string { return e.msg }

// validateBlockCanvas checks that a block query's canvas parameter names an
// existing tab, or is empty for Home. Returns nil when valid, or a validation
// error with the correct HTTP status code when invalid. See apiList in api.go.

func validateBlockCanvas(s *Service, r *http.Request) error {
	t, _ := s.app.Types.Get(r.PathValue("type"))
	if t.Name != records.BlockType {
		return nil // only blocks need canvas validation
	}
	c := r.URL.Query().Get("canvas")
	if c == "" || !r.URL.Query().Has("canvas") {
		goto checkWhere // no canvas param or empty — always valid
	}
	if s.app.Chat.HasCanvas(c) {
		return nil // the named tab exists — fine
	}
	return &canvasValidationError{code: "not_found", msg: "no tab has the id " + strconv.Quote(c) + `; Home is canvas= with nothing after it, and GET /api/canvas lists the tabs beside it`, status: http.StatusNotFound}

checkWhere:
	for _, where := range r.URL.Query()["where"] {
		f := strings.SplitN(where, "=", 2)
		if len(f) != 2 || f[0] != "canvas" {
			continue
		}
		cid := fold.Key(f[1])
		if cid != "" {
			return &canvasValidationError{code: "invalid", msg: "use ?canvas=<tab-id> to query blocks on a specific tab; Home is canvas= with nothing after it, and GET /api/canvas lists the tabs beside it", status: http.StatusUnprocessableEntity}
		}
	}
	return nil
}

// buildListAnswer constructs the list response from filtered records: each
// record as it always was (title, writer), pagination metadata when asked,
// and the home entry for canvas-type responses. See apiList in api.go.
func buildListAnswer(s *Service, r *http.Request, recs []*store.Record, size, page int, only []string) (any, error) {
	type written struct {
		*store.Record
		Title     string `json:"title"`
		WrittenBy string `json:"written_by"`
	}

	var about map[string]any
	if page > 0 {
		recs, about = onePage(r, recs, size, page)
	}
	writers := s.app.Records.WritersFor(false)
	out := make([]written, 0, len(recs))
	for _, rec := range recs {
		out = append(out, written{listed(rec, only), s.apiTitle(rec), writers.Of(rec.Type, rec).Words})
	}
	answer := map[string]any{"type": r.PathValue("type"), "count": len(recs), "records": out, "untrusted": "each record's title and fields were written by its written_by: " + records.Untrusted}
	for k, v := range about {
		answer[k] = v
	}
	if t, ok := s.app.Types.Get(r.PathValue("type")); ok && t.Name == records.CanvasType {
		answer["home"] = map[string]any{"id": "", "name": "Home", "page": "/", "said": `Home is always there, as canvas "" (or left out); the records are the tabs beside it`}
	}
	return answer, nil
}
