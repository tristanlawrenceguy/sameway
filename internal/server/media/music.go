package media

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/tristanlawrenceguy/sameway/internal/convert"
	"github.com/tristanlawrenceguy/sameway/internal/fold"
	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/relate"
	"github.com/tristanlawrenceguy/sameway/internal/store"
)

// Music is kept as it came, so a lossless file stays lossless, and what
// it is comes from its own tags (convert/music.go): its title in place of
// its file name, who it is by, its album and where on it, and its words
// when it carries them. A track's page lists its album, and the player
// goes on to the next (the media component). Music is not written down by
// itself: speech-to-text hears a song as nonsense; the press is still
// there for someone who wants to try.

// isMusic says a file's tags named who it is by or its album.
func isMusic(rec *store.Record) bool {
	artist, _ := rec.Fields["artist"].(string)
	album, _ := rec.Fields["album"].(string)
	return rec.Fields["kind"] == "audio" && (artist != "" || album != "")
}

// keepSong reads a kept sound file's tags into its record, and says
// whether it is music.
func (s *Service) keepSong(id, name, path string) bool {
	t, _ := s.app.Types.Get(records.FileType)
	if _, has := t.Field("album"); !has {
		return false // a workspace with a file type of its own, from before
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	song, ok := convert.SongOf(f)
	if !ok {
		return false
	}
	fields := map[string]any{"artist": song.Artist, "album": song.Album}
	if song.Track > 0 {
		fields["track"] = song.Track
	}
	if song.Disc > 0 {
		fields["disc"] = song.Disc
	}
	if rec, err := s.app.Store.Get(records.FileType, id); err == nil && song.Title != "" && rec.Fields["title"] == strings.TrimSuffix(name, filepath.Ext(name)) {
		fields["title"] = song.Title // only while it is still the file's name
	}
	if song.Lyrics != "" {
		fields["text"] = song.Lyrics
	}
	_, err = s.fileSays(id, fields)
	return err == nil
}

// albumOf is the tracks of a piece of music's album, in order, as the
// media component lists them; none when it is the only one kept.
func (s *Service) albumOf(rec *store.Record) []any {
	album, _ := rec.Fields["album"].(string)
	if !isMusic(rec) || album == "" {
		return nil
	}
	recs, err := s.app.Store.List(records.FileType, store.ListOptions{})
	if err != nil {
		return nil
	}
	var on []*store.Record
	for _, r := range recs {
		if other, _ := r.Fields["album"].(string); r.Fields["kind"] == "audio" && fold.Same(other, album) {
			on = append(on, r)
		}
	}
	if len(on) < 2 {
		return nil
	}
	sort.SliceStable(on, func(i, j int) bool {
		if a, b := numberOf(on[i], "disc", 1), numberOf(on[j], "disc", 1); a != b {
			return a < b // a second disc's tracks after the first's
		}
		a, b := trackOf(on[i]), trackOf(on[j])
		if a != b {
			return a < b
		}
		return strings.ToLower(titleOf(on[i])) < strings.ToLower(titleOf(on[j]))
	})
	return tracksOf(on, rec.ID)
}

// tracksOf is tracks as the media component lists them, the one the
// player holds marked.
func tracksOf(on []*store.Record, current string) []any {
	out := make([]any, 0, len(on))
	for _, r := range on {
		name, _ := r.Fields["name"].(string)
		track := map[string]any{"title": titleOf(r), "href": relate.Page(records.FileType, r.ID), "src": "/files/" + r.ID, "type": convert.MediaType(name, "audio"), "skipTo": skipTo(r)}
		if skip := numberOf(r, "skip", 0); skip > 0 {
			track["skip"] = skip
		}
		if r.ID == current {
			track["current"] = true
		}
		out = append(out, track)
	}
	return out
}

// skipTo is where a track's skip is saved, as any of its fields is: the
// player's Start here next time posts the second it is at there, so the
// change is in the activity and can be undone like one made by hand.
func skipTo(r *store.Record) string { return relate.Page(records.FileType, r.ID) + "/props" }

// PlaylistExtras is a playlist's page playing it: the player holds its
// first track, with every track under it in the playlist's order, and
// goes on to the next as an album does. A track whose file is gone, or
// is no sound, is left out.
func (s *Service) PlaylistExtras(rec *store.Record) string {
	ids, _ := rec.Fields["tracks"].([]any)
	var on []*store.Record
	for _, id := range ids {
		if r, err := s.app.Store.Get(records.FileType, fmt.Sprint(id)); err == nil && r.Fields["kind"] == "audio" {
			on = append(on, r)
		}
	}
	if len(on) == 0 {
		return ""
	}
	props := s.recordingOf(on[0])
	delete(props, "cues") // a playlist's page is for playing; a track's words are on its own page
	delete(props, "downloads")
	delete(props, "about") // the first track's alone, and stale once the next plays
	props["id"], props["none"] = "playlist-"+rec.ID, "Each track's words are on its own page."
	props["tracks"], props["album"] = tracksOf(on, on[0].ID), titleOf(rec)
	return string(s.Component("media", props))
}

func titleOf(r *store.Record) string { t, _ := r.Fields["title"].(string); return t }

// trackOf is where on its album a track is; one that does not say comes last.
func trackOf(r *store.Record) int64 { return numberOf(r, "track", 1<<30) }

// numberOf is a whole number a file's field holds, or none when it holds
// nothing above zero.
func numberOf(r *store.Record, field string, none int64) int64 {
	switch n := r.Fields[field].(type) {
	case int64:
		if n > 0 {
			return n
		}
	case int:
		if n > 0 {
			return int64(n)
		}
	}
	return none
}
