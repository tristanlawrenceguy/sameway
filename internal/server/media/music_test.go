package media_test

import (
	"bytes"
	"encoding/binary"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/convert"
	"github.com/tristanlawrenceguy/sameway/internal/export"
	"github.com/tristanlawrenceguy/sameway/internal/records"
)

// flac is the start of a FLAC as a real one has it: how it was made
// (44.1 kHz, 16 bit, stereo), then its tags; no sound follows.
func flac(tags ...string) string {
	var b bytes.Buffer
	b.WriteString("fLaC")
	info := make([]byte, 34)
	info[10], info[11], info[12], info[13] = 0x0A, 0xC4, 0x42, 0xF0 // 44100 Hz, 2 channels, 16 bits
	b.Write([]byte{0x00, 0, 0, 34})
	b.Write(info)
	var c bytes.Buffer
	str := func(s string) {
		binary.Write(&c, binary.LittleEndian, uint32(len(s)))
		c.WriteString(s)
	}
	str("test")
	binary.Write(&c, binary.LittleEndian, uint32(len(tags)))
	for _, t := range tags {
		str(t)
	}
	b.Write([]byte{0x84, byte(c.Len() >> 16), byte(c.Len() >> 8), byte(c.Len())})
	b.Write(c.Bytes())
	return b.String()
}

// A piece of music says what it is: its tags give its title, who it is
// by, its album and where on it, and how a lossless file was made is
// said beside it. A track's page lists its album in order, each track a
// link, the one open marked; music is not sent to be written down by
// itself; and a recording with no tags is left a recording.
func TestMusicSaysWhatItIsAndListsItsAlbum(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	add := func(name, content string) string {
		t.Helper()
		body, ct := multipartFile(t, name, content, nil)
		res := do(t, h, http.MethodPost, "/t/file/upload", body, ct)
		wantStatus(t, res, http.StatusSeeOther)
		return strings.TrimPrefix(res.Header().Get("Location"), "/t/file/")
	}
	second := add("02-track.flac", flac("TITLE=Low Tide", "ARTIST=Mara Ellison", "ALBUM=Harbour Songs", "TRACKNUMBER=2"))
	first := add("01-track.flac", flac("TITLE=First Light", "ARTIST=Mara Ellison", "ALBUM=Harbour Songs", "TRACKNUMBER=1"))
	memo := add("memo.flac", flac())

	rec, err := a.Store.Get("file", second)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Fields["title"] != "Low Tide" || rec.Fields["artist"] != "Mara Ellison" || rec.Fields["album"] != "Harbour Songs" || rec.Fields["track"] != int64(2) || rec.Fields["status"] != "ready" {
		t.Fatalf("its tags say what it is: %v", rec.Fields)
	}
	page := get(t, h, "/t/file/"+second).Body.String()
	for _, want := range []string{"Mara Ellison · FLAC · 44.1 kHz, 16 bit", `id="media-` + second + `-album">Harbour Songs<span class="sw-visually-hidden">, 2 tracks</span>`,
		`<li class="sw-media__track"><a class="sw-link" href="/t/file/` + first + `" data-src="/files/` + first + `" data-type="audio/flac" data-skip-to="/t/file/` + first + `/props">First Light</a></li><li class="sw-media__track" aria-current="true"><a class="sw-link" href="/t/file/` + second + `"`} {
		if !strings.Contains(page, want) {
			t.Errorf("the track's page should have %s\n%s", want, page)
		}
	}
	if strings.Contains(page, "data-auto") || strings.Contains(page, "autoplay") {
		t.Error("music is not written down by itself, and never plays by itself")
	}
	plain, _ := a.Store.Get("file", memo)
	if plain.Fields["title"] != "memo" || plain.Fields["album"] != nil && plain.Fields["album"] != "" {
		t.Errorf("a recording with no tags stays a recording: %v", plain.Fields)
	}
	if page := get(t, h, "/t/file/"+memo).Body.String(); strings.Contains(page, "sw-media__tracks") {
		t.Error("and has no album")
	}
	if got := convert.Lossless([]byte("ID3 not a flac at all, but long enough")); got != "" {
		t.Errorf("only a FLAC says how it was made: %q", got)
	}
}

// A playlist is music in an order of the person's own: tracks named by
// their titles, from whatever albums, and its page plays them in that
// order, the first held by the player. A file that is no sound is left
// out, and a playlist with nothing to play shows no player.
func TestAPlaylistPlaysItsTracksInItsOwnOrder(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	add := func(name, content string) string {
		t.Helper()
		body, ct := multipartFile(t, name, content, nil)
		res := do(t, h, http.MethodPost, "/t/file/upload", body, ct)
		wantStatus(t, res, http.StatusSeeOther)
		return strings.TrimPrefix(res.Header().Get("Location"), "/t/file/")
	}
	tide := add("a.flac", flac("TITLE=Low Tide", "ARTIST=Mara Ellison", "ALBUM=Harbour Songs", "TRACKNUMBER=2"))
	road := add("b.flac", flac("TITLE=Open Road", "ARTIST=The Lanterns", "ALBUM=Night Drive", "TRACKNUMBER=7"))
	notes := add("notes.txt", "not music")

	list, _, err := records.Write(a.Store, "created", "playlist", "", map[string]any{"title": "Evening", "tracks": []any{"Open Road", "Low Tide", notes}})
	if err != nil {
		t.Fatal(err)
	}
	page := get(t, h, "/t/playlist/"+list.ID).Body.String()
	for _, want := range []string{`id="playlist-` + list.ID + `-title">Open Road<`, `<source src="/files/` + road + `"`,
		`-album">Evening<span class="sw-visually-hidden">, 2 tracks</span>`,
		`<li class="sw-media__track" aria-current="true"><a class="sw-link" href="/t/file/` + road + `" data-src="/files/` + road + `" data-type="audio/flac" data-skip-to="/t/file/` + road + `/props">Open Road</a></li><li class="sw-media__track"><a class="sw-link" href="/t/file/` + tide + `"`} {
		if !strings.Contains(page, want) {
			t.Errorf("the playlist's page should have %s\n%s", want, page)
		}
	}
	if strings.Contains(page, "autoplay") {
		t.Error("nothing plays by itself")
	}
	empty, _, err := records.Write(a.Store, "created", "playlist", "", map[string]any{"title": "Later"})
	if err != nil {
		t.Fatal(err)
	}
	if page := get(t, h, "/t/playlist/"+empty.ID).Body.String(); strings.Contains(page, "sw-media") {
		t.Error("a playlist with nothing in it has no player")
	}
}

// A second disc's tracks come after the first's, though both count from
// one; and a track told to skip its start begins after it, on its own
// page, on its album and in a playlist, while its download is the whole
// file.
func TestDiscsKeepTheirOrderAndATrackSkipsItsStart(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	add := func(name, content string) string {
		t.Helper()
		body, ct := multipartFile(t, name, content, nil)
		res := do(t, h, http.MethodPost, "/t/file/upload", body, ct)
		wantStatus(t, res, http.StatusSeeOther)
		return strings.TrimPrefix(res.Header().Get("Location"), "/t/file/")
	}
	late := add("b1.flac", flac("TITLE=Encore", "ARTIST=Mara Ellison", "ALBUM=Live", "TRACKNUMBER=1", "DISCNUMBER=2"))
	first := add("a1.flac", flac("TITLE=Opening", "ARTIST=Mara Ellison", "ALBUM=Live", "TRACKNUMBER=1"))
	second := add("a2.flac", flac("TITLE=Second", "ARTIST=Mara Ellison", "ALBUM=Live", "TRACKNUMBER=2"))
	if _, _, err := records.Write(a.Store, "updated", "file", late, map[string]any{"skip": 40}); err != nil {
		t.Fatal(err)
	}
	page := get(t, h, "/t/file/"+late).Body.String()
	for _, want := range []string{`<source src="/files/` + late + `#t=40"`, `href="/files/` + late + `" download`, `data-src="/files/` + late + `#t=40"`} {
		if !strings.Contains(page, want) {
			t.Errorf("the track's page should have %s\n%s", want, page)
		}
	}
	if i, j, k := strings.Index(page, `data-src="/files/`+first), strings.Index(page, `data-src="/files/`+second), strings.Index(page, `data-src="/files/`+late); !(i >= 0 && i < j && j < k) {
		t.Errorf("the second disc comes after the first: %d %d %d", i, j, k)
	}
	list, _, err := records.Write(a.Store, "created", "playlist", "", map[string]any{"title": "Evening", "tracks": []any{late, first}})
	if err != nil {
		t.Fatal(err)
	}
	if page := get(t, h, "/t/playlist/"+list.ID).Body.String(); !strings.Contains(page, `<source src="/files/`+late+`#t=40"`) || strings.Contains(page, `/files/`+first+`#t`) {
		t.Errorf("a playlist skips the same start, and only that track's\n%s", page)
	}
}

// A file that says no track, disc or skip lists none of them, on its page
// or as words for an agent: they were kept as 0 and the page said "Track
// number 0" on a document. A number the file does have is still said.
func TestAFileWithNoTrackDiscOrSkipListsNone(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	add := func(name, content string) string {
		t.Helper()
		body, ct := multipartFile(t, name, content, nil)
		res := do(t, h, http.MethodPost, "/t/file/upload", body, ct)
		wantStatus(t, res, http.StatusSeeOther)
		return strings.TrimPrefix(res.Header().Get("Location"), "/t/file/")
	}
	labels := []string{"Track", "Disc", "Skip intro"}
	says := func(id string) (page string, words string) {
		t.Helper()
		rec, err := a.Store.Get("file", id)
		if err != nil {
			t.Fatal(err)
		}
		ty, _ := a.Types.Get("file")
		facts, _ := export.Text(ty, rec.Fields, nil, time.UTC, true)
		for _, f := range facts {
			words += f.Name + " " + f.Value + "\n"
		}
		return get(t, h, "/t/file/"+id).Body.String(), words
	}
	for _, id := range []string{add("notes.txt", "Bring the ladder back on Friday."), add("memo.flac", flac())} {
		page, words := says(id)
		for _, label := range labels {
			if strings.Contains(page, "<dt>"+label+"</dt>") || strings.Contains(words, label) {
				t.Errorf("a file with no %s should not list it\n%s", label, words)
			}
		}
	}
	song := add("b2.flac", flac("TITLE=Encore", "ARTIST=Mara Ellison", "ALBUM=Live", "TRACKNUMBER=3", "DISCNUMBER=2"))
	if _, _, err := records.Write(a.Store, "updated", "file", song, map[string]any{"skip": 40}); err != nil {
		t.Fatal(err)
	}
	page, words := says(song)
	for _, want := range []string{"Track 3", "Disc 2", "Skip intro 40"} {
		label := want[:strings.LastIndex(want, " ")]
		if !strings.Contains(page, "<dt>"+label+"</dt>") || !strings.Contains(words, want) {
			t.Errorf("a number the file has is still said: %s\n%s", want, words)
		}
	}
}
