package server

import (
	"context"
	"net/http"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/server/channels"
)

// channelsRoutes are Telegram, phone calls and text messages
// (internal/server/channels), which needs of the server only web.Deps and
// where the internet reaches it.
func channelsRoutes() []route {
	return served(channels.Routes, func(s *Server) *channels.Service { return s.channels })
}

var _ channels.Deps = face{}

func (f face) InternetAt(r *http.Request) string { return f.internetAt(r) } // question.go

// KeepTelegram reads what was sent to the bot and answers it, as its
// background job does (channels/telegram.go); a test runs one round.
func (s *Server) KeepTelegram(ctx context.Context, now time.Time) error {
	return s.channels.KeepTelegram(ctx, now)
}
