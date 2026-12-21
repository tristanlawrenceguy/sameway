package server

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
)

// asset is the stylesheet or the page script as it is sent: whole, and
// packed smaller for a browser that takes gzip, under a name for exactly
// these bytes (its ETag). Both are joined once, when the server is made.
type asset struct {
	kind   string // its Content-Type
	plain  []byte
	packed []byte // plain through gzip
	tag    string // the ETag: changes when one byte of plain does
}

func newAsset(kind, text string) asset {
	a := asset{kind: kind, plain: []byte(text)}
	var b bytes.Buffer
	z, _ := gzip.NewWriterLevel(&b, gzip.BestCompression)
	z.Write(a.plain)
	z.Close()
	a.packed = b.Bytes()
	sum := sha256.Sum256(a.plain)
	a.tag = `"` + hex.EncodeToString(sum[:8]) + `"`
	return a
}

// serve sends the asset. A browser still asks each time (no-cache), so a
// new release is taken at once, but one that holds these bytes already is
// told so (304) instead of being sent them again on every page.
func (a asset) serve(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Type", a.kind)
	h.Set("Cache-Control", "no-cache")
	h.Set("ETag", a.tag)
	h.Set("Vary", "Accept-Encoding")
	if holds(r.Header.Get("If-None-Match"), a.tag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	if takesGzip(r) {
		h.Set("Content-Encoding", "gzip")
		w.Write(a.packed)
		return
	}
	w.Write(a.plain)
}

// holds reports whether an If-None-Match header names tag, as it is or
// as a weak match (W/), or names anything (*).
func holds(header, tag string) bool {
	for _, t := range strings.Split(header, ",") {
		t = strings.TrimPrefix(strings.TrimSpace(t), "W/")
		if t == tag || t == "*" {
			return true
		}
	}
	return false
}

// takesGzip reports whether the browser said it reads gzip and did not
// refuse it (q=0).
func takesGzip(r *http.Request) bool {
	for _, enc := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		name, q, _ := strings.Cut(strings.TrimSpace(enc), ";")
		if strings.EqualFold(strings.TrimSpace(name), "gzip") {
			q = strings.TrimSpace(q)
			return q != "q=0" && q != "q=0.0" && q != "q=0.00" && q != "q=0.000"
		}
	}
	return false
}

// stylesheet serves the design system's css, joined.
func (s *Server) stylesheet(w http.ResponseWriter, r *http.Request) { s.css.serve(w, r) }

// script serves the page scripts and the components' enhancements, joined.
func (s *Server) script(w http.ResponseWriter, r *http.Request) { s.js.serve(w, r) }
