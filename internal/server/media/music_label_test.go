package media_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/records"
)

// A file's metadata uses short human-readable labels, not verbose ones.
// "Track number" becomes "Track", "Disc number" becomes "Disc", and
// "Skip the start" becomes "Skip intro" — words a person would actually
// say when describing their own content. This covers acceptance items 1
// and 2: the detail page shows readable term/definition pairs, not raw
// field names from the schema's internal descriptions.
func TestFileMetadataLabelsAreReadable(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	add := func(name, content string) string {
		t.Helper()
		body, ct := multipartFile(t, name, content, nil)
		res := do(t, h, http.MethodPost, "/t/file/upload", body, ct)
		wantStatus(t, res, http.StatusSeeOther)
		return strings.TrimPrefix(res.Header().Get("Location"), "/t/file/")
	}

	song := add("song.flac", flac("TITLE=Song One", "ARTIST=Artist", "ALBUM=Album", "TRACKNUMBER=3", "DISCNUMBER=2"))
	if _, _, err := records.Write(a.Store, "updated", "file", song, map[string]any{"skip": 40}); err != nil {
		t.Fatal(err)
	}

	page := get(t, h, "/t/file/"+song).Body.String()

	// The page should show short labels as <dt> terms.
	for _, want := range []string{`<dt>Track</dt>`, `<dt>Disc</dt>`, `<dt>Skip intro</dt>`} {
		if !strings.Contains(page, want) {
			t.Errorf("the detail page should have readable label %s\n%s", want, page)
		}
	}

	// The page should NOT show the old verbose labels as <dt> terms.
	for _, bad := range []string{`<dt>Track number</dt>`, `<dt>Disc number</dt>`, `<dt>Skip the start</dt>`} {
		if strings.Contains(page, bad) {
			t.Errorf("the detail page should not have verbose label %s\n%s", bad, page)
		}
	}

	// The full term+value pairs should be readable too.
	for _, want := range []string{`<dd data-prop="track" data-label="Track">3</dd>`, `<dd data-prop="disc" data-label="Disc">2</dd>`, `<dd data-prop="skip" data-label="Skip intro">40</dd>`} {
		if !strings.Contains(page, want) {
			t.Errorf("the detail page should show the pair %s\n%s", want, page)
		}
	}

	// The old verbose pairs should not appear.
	for _, bad := range []string{`<dd data-prop="track" data-label="Track number">3</dd>`, `<dd data-prop="disc" data-label="Disc number">2</dd>`, `<dd data-prop="skip" data-label="Skip the start">40</dd>`} {
		if strings.Contains(page, bad) {
			t.Errorf("the detail page should not show the pair %s\n%s", bad, page)
		}
	}
}
