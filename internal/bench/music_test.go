package bench

import (
	"fmt"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/app"
)

// music is a file kept from the address the person gave, asked first with
// the address whole, and music already kept found by who it is by.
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
	}
}
