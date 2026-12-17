package media_test

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/server/servertest"
)

// Talking before a song is skipped with one press while listening: the
// player of a piece of music, and each track under it, says where its
// skip is saved, and what the player's Start here next time sends there
// keeps that second. The answer is the outcome itself, with its Undo, for
// the player to say where it is; the change is in the activity, and Undo
// puts the start back. A recording that is not music is offered none.
func TestAPressWhileListeningKeepsWhereATrackStarts(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	add := func(name, content string) string {
		t.Helper()
		body, ct := multipartFile(t, name, content, nil)
		res := do(t, h, http.MethodPost, "/t/file/upload", body, ct)
		wantStatus(t, res, http.StatusSeeOther)
		return strings.TrimPrefix(res.Header().Get("Location"), "/t/file/")
	}
	first := add("a1.flac", flac("TITLE=Opening", "ARTIST=Mara Ellison", "ALBUM=Live", "TRACKNUMBER=1"))
	second := add("a2.flac", flac("TITLE=Second", "ARTIST=Mara Ellison", "ALBUM=Live", "TRACKNUMBER=2"))
	memo := add("memo.flac", flac())

	page := get(t, h, "/t/file/"+first).Body.String()
	for _, want := range []string{
		`<audio class="sw-media__player" controls preload="metadata" aria-labelledby="media-` + first + `-title" data-skip-to="/t/file/` + first + `/props">`,
		`data-src="/files/` + second + `" data-type="audio/flac" data-skip-to="/t/file/` + second + `/props"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("a track's page should say where each skip is saved: %s\n%s", want, page)
		}
	}
	if page := get(t, h, "/t/file/"+memo).Body.String(); strings.Contains(page, "data-skip-to") {
		t.Errorf("a recording that is not music has no start to keep\n%s", page)
	}
	list, _, err := records.Write(a.Store, "created", "playlist", "", map[string]any{"title": "Evening", "tracks": []any{second, first}})
	if err != nil {
		t.Fatal(err)
	}
	if page := get(t, h, "/t/playlist/"+list.ID).Body.String(); !strings.Contains(page, `data-skip-to="/t/file/`+second+`/props">Second</a>`) {
		t.Errorf("a playlist's tracks say it too\n%s", page)
	}

	// What the player sends, 42 seconds in.
	press := func(path, body string) string {
		t.Helper()
		res := servertest.Headed(t, h, http.MethodPost, path, body, map[string]string{"Content-Type": "application/x-www-form-urlencoded", "X-Requested-With": "sameway-mark"})
		wantStatus(t, res, http.StatusOK)
		return res.Body.String()
	}
	skipOf := func() any {
		t.Helper()
		rec, err := a.Store.Get("file", second)
		if err != nil {
			t.Fatal(err)
		}
		return rec.Fields["skip"]
	}
	out := press("/t/file/"+second+"/props", "prop-skip=42")
	if got := skipOf(); got != int64(42) {
		t.Fatalf("the track's skip should be 42, is %v", got)
	}
	if !strings.Contains(out, `data-outcome="done"`) || !strings.Contains(said(out), "Skip intro changed from 0 to 42.") {
		t.Errorf("the answer says what changed, for the player to say: %s", said(out))
	}
	undo := regexp.MustCompile(`<form method="post" action="(/activity/[^"]+/undo)" class="sw-outcome__undo">`).FindStringSubmatch(out)
	if undo == nil {
		t.Fatalf("the answer carries its Undo\n%s", out)
	}
	for _, at := range []string{"/t/file/" + second, "/t/playlist/" + list.ID} {
		if page := get(t, h, at).Body.String(); !strings.Contains(page, `/files/`+second+`#t=42"`) {
			t.Errorf("%s should start the track 42 seconds in from now on\n%s", at, page)
		}
	}
	if log := said(get(t, h, "/activity").Body.String()); !strings.Contains(log, "Second") {
		t.Errorf("the change is in the activity: %s", truncate(log))
	}
	if back := press(undo[1], ""); !strings.Contains(said(back), "Undone") {
		t.Errorf("Undo says it is undone: %s", said(back))
	}
	if got := skipOf(); got != int64(0) {
		t.Errorf("Undo puts the start back: skip is %v", got)
	}
}
