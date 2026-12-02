package convert

import (
	"fmt"
	"io"
	"strings"

	"github.com/dhowden/tag"
)

// A piece of music says what it is in its own tags: its title, who it is
// by, the album it is from and where on it, and sometimes its words.
// Every music file carries them (ID3 in an MP3, Vorbis comments in a FLAC
// or an Ogg, atoms in an M4A), and without them an album kept as files is
// a list of names like 03-track.flac.

// Song is what a music file's tags say; what one does not say is empty.
type Song struct {
	Title, Artist, Album, Lyrics string
	Track, Disc                  int
}

// SongOf reads a sound file's tags. ok is false when it has none that say
// who or what it is: a voice memo, a meeting's recording.
func SongOf(r io.ReadSeeker) (s Song, ok bool) {
	defer func() { // a file cut short, or not what its name says
		if recover() != nil {
			s, ok = Song{}, false
		}
	}()
	m, err := tag.ReadFrom(r)
	if err != nil {
		return Song{}, false
	}
	s = Song{Title: oneLine(m.Title()), Artist: oneLine(m.Artist()), Album: oneLine(m.Album()), Lyrics: strings.TrimSpace(m.Lyrics())}
	if s.Artist == "" {
		s.Artist = oneLine(m.AlbumArtist())
	}
	s.Track, _ = m.Track()
	s.Disc, _ = m.Disc()
	return s, s.Artist != "" || s.Album != ""
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(s, "\x00", " ")), " ")
}

// Lossless says how a FLAC was made, from the start of its file, as
// people say it: 44.1 kHz, 16 bit. "" for anything else.
func Lossless(head []byte) string {
	if len(head) < 26 || string(head[:4]) != "fLaC" || head[4]&0x7f != 0 {
		return ""
	}
	b := head[18:22] // STREAMINFO: 20 bits of rate, 3 of channels, 5 of depth
	rate := int(b[0])<<12 | int(b[1])<<4 | int(b[2])>>4
	bits := (int(b[2]&1)<<4 | int(b[3])>>4) + 1
	if rate == 0 {
		return ""
	}
	khz := strings.TrimSuffix(fmt.Sprintf("%.1f", float64(rate)/1000), ".0")
	return fmt.Sprintf("%s kHz, %d bit", khz, bits)
}
