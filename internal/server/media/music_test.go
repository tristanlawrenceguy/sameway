package media_test

import (
	"bytes"
	"encoding/binary"
	"net/http"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/convert"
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
		`<li class="sw-media__track"><a class="sw-link" href="/t/file/` + first + `" data-src="/files/` + first + `" data-type="audio/flac">First Light</a></li><li class="sw-media__track" aria-current="true"><a class="sw-link" href="/t/file/` + second + `"`} {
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
