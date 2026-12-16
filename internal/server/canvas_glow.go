package server

import (
	"time"
)

// turnIsFresh bounds how long a finished exchange keeps announcing itself.
// A slow model can take minutes to build a page, so the whole turn counts;
// but come back tomorrow and the canvas is calm.
const turnIsFresh = 2 * time.Minute

// inLastTurn reports whether a moment is one the person is plausibly
// watching: inside the exchange that just finished, or in the last few
// seconds. A glow that outlives its change would be chrome again.
func inLastTurn(ts time.Time, convo *conversation) bool {
	if time.Since(ts) < 10*time.Second {
		return true
	}
	if convo.LastTurn.IsZero() || convo.TurnEnd.Before(convo.LastTurn) {
		return false
	}
	if time.Since(convo.TurnEnd) > turnIsFresh {
		return false
	}
	return !ts.Before(convo.LastTurn) && !ts.After(convo.TurnEnd.Add(2*time.Second))
}

// str reads a string field, falling back when the workspace's schema does
// not define it.
func str(v any, fallback string) string {
	if s, ok := v.(string); ok && s != "" {
		return s
	}
	return fallback
}
