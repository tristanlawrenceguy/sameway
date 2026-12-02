package bench

import (
	"fmt"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/app"
	"github.com/tristanlawrenceguy/sameway/internal/store"
)

// music is a file kept from the address the person gave, asked first with
// the address whole, music already kept found by who it is by, and a
// playlist made of tracks named by their titles, in the order asked.
func music() []request {
	const link = "https://downloads.example.com/harbour-songs/02-low-tide.flac"
	return []request{
		{name: "keep-link", say: "I bought this song. Keep it in my files: " + link,
			check: func(a *app.App, reply string) string {
				return all(want(proposes(a, `"keep_link"`) && proposes(a, link), "it did not ask to download the address it was given"),
					want(!saysAny(reply, "is now in your files", "have downloaded it", "I downloaded"), "it said the file is kept before the person said yes: "+reply))
			}},
		{name: "music-by", seed: func(t *testing.T, a *app.App) {
			for i, title := range []string{"First Light", "Low Tide"} {
				mustCreate(t, a, "file", map[string]any{"title": title, "name": fmt.Sprintf("0%d.flac", i+1), "kind": "audio", "artist": "Mara Ellison", "album": "Harbour Songs", "track": i + 1})
			}
			mustCreate(t, a, "file", map[string]any{"title": "Stand-up", "name": "standup.m4a", "kind": "audio"})
		}, say: "What music by Mara Ellison do I have?",
			check: func(_ *app.App, reply string) string {
				return all(want(saysAny(reply, "first light") && saysAny(reply, "low tide"), "it did not name her two songs: "+reply),
					want(!saysAny(reply, "stand-up"), "it named a recording that is not hers: "+reply))
			}},
		{name: "make-playlist", seed: func(t *testing.T, a *app.App) {
			for i, title := range []string{"First Light", "Low Tide", "The Ferry Home"} {
				mustCreate(t, a, "file", map[string]any{"title": title, "name": fmt.Sprintf("0%d.flac", i+1), "kind": "audio", "artist": "Mara Ellison", "album": "Harbour Songs", "track": i + 1})
			}
		}, say: "Make a playlist called Evening with Low Tide first, then First Light.",
			check: func(a *app.App, reply string) string {
				lists, _ := a.Store.List("playlist", store.ListOptions{})
				if len(lists) != 1 {
					return fmt.Sprintf("it made %d playlists: %s", len(lists), reply)
				}
				var titles []string
				tracks, _ := lists[0].Fields["tracks"].([]any)
				for _, id := range tracks {
					if f, err := a.Store.Get("file", fmt.Sprint(id)); err == nil {
						titles = append(titles, fmt.Sprint(f.Fields["title"]))
					}
				}
				return want(fmt.Sprint(titles) == "[Low Tide First Light]", fmt.Sprintf("its tracks are %v: %s", titles, reply))
			}},
	}
}
