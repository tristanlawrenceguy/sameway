package server_test

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// The script and the stylesheet are on every page. A browser that holds
// them is told so rather than sent them again, and one that reads gzip is
// sent them packed.
func TestAssetsAreNotSentTwiceAndArePacked(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)
	for _, path := range []string{"/design/sameway.css", "/design/sameway.js"} {
		whole := get(t, h, path)
		wantStatus(t, whole, http.StatusOK)
		tag := whole.Header().Get("ETag")
		if tag == "" {
			t.Fatalf("%s: no ETag, so a browser fetches it whole on every page", path)
		}
		if enc := whole.Header().Get("Content-Encoding"); enc != "" {
			t.Errorf("%s: sent %q to a browser that did not ask for it", path, enc)
		}

		again := httptest.NewRequest(http.MethodGet, path, nil)
		again.Header.Set("If-None-Match", tag)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, again)
		if rec.Code != http.StatusNotModified || rec.Body.Len() != 0 {
			t.Errorf("%s: asked again with its ETag, got %d and %d bytes; want 304 and none", path, rec.Code, rec.Body.Len())
		}

		zipped := httptest.NewRequest(http.MethodGet, path, nil)
		zipped.Header.Set("Accept-Encoding", "br, gzip;q=0.8")
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, zipped)
		if rec.Header().Get("Content-Encoding") != "gzip" || rec.Header().Get("Vary") != "Accept-Encoding" {
			t.Fatalf("%s: encoding %q, vary %q; want gzip and Accept-Encoding", path, rec.Header().Get("Content-Encoding"), rec.Header().Get("Vary"))
		}
		z, err := gzip.NewReader(rec.Body)
		if err != nil {
			t.Fatal(err)
		}
		got, _ := io.ReadAll(z)
		if !bytes.Equal(got, whole.Body.Bytes()) {
			t.Errorf("%s: unpacked it is not what is sent whole", path)
		}
		if rec.Body.Len() >= whole.Body.Len()/2 {
			t.Errorf("%s: packed is %d bytes of %d", path, len(got), whole.Body.Len())
		}

		refused := httptest.NewRequest(http.MethodGet, path, nil)
		refused.Header.Set("Accept-Encoding", "gzip;q=0")
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, refused)
		if rec.Header().Get("Content-Encoding") != "" {
			t.Errorf("%s: gzip sent to a browser that refused it", path)
		}
	}
}
