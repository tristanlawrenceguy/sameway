package server

import (
	"context"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/runner"
	"github.com/tristanlawrenceguy/sameway/internal/workspace"
)

// BackgroundJobs are the server's work while it runs, with or without a
// page open, for the app's runner (internal/runner) to do. Each keeps the
// interval it had on its own loop, or comes at the time set for it.
//
// A job for something a person sets up says with On whether it is set
// up, so Help tells the work under way from the work that waits.
func (s *Server) BackgroundJobs() []runner.Job {
	cfg := func() *workspace.Config { return &s.app.Workspace.Config }
	jobs := []runner.Job{
		{Name: "Reminders ring", Every: 5 * time.Second, Run: func(_ context.Context, now time.Time) error {
			s.Ring(now) // ring.go
			return nil
		}},
		// Transcripts from Teams and Zoom: looked for every few seconds,
		// fetched at most every five minutes (media/meeting_fetch.go).
		{Name: "Meeting transcripts from Teams and Zoom", Every: 5 * time.Second, Run: func(_ context.Context, now time.Time) error {
			return s.FetchMeetings(now)
		}},
		{Name: "Phones looked for on the home Wi-Fi", Every: 30 * time.Second, Wait: true, On: func() bool { return len(s.lanDevices()) > 0 }, Run: func(context.Context, time.Time) error {
			s.lookHome() // home_wifi.go
			return nil
		}},
		// Only while no hub is set, and only in the real program, which
		// says how to look (LookForHubs; home_devices.go).
		{Name: "A hub for the home's devices looked for", Every: 5 * time.Minute, On: s.hasDevices, Run: func(ctx context.Context, _ time.Time) error {
			return s.lookForHub(ctx)
		}},
		{Name: "Calendars kept in step", Every: time.Hour, On: func() bool { return len(s.calendarLinks()) > 0 }, Run: s.keepCalendars},        // calendar_links.go
		{Name: "Daily copy in the cloud folder", Every: time.Hour, On: func() bool { return cfg().Backup.Folder != "" }, Run: s.keepCloudCopy}, // cloud_backup.go
		{Name: "Changes passed through the cloud folder", Every: 15 * time.Second, Wait: true, On: func() bool { return s.app.Store.Meta("cloudsync:id") != "" }, Run: func(context.Context, time.Time) error {
			return s.syncRound() // cloud_sync.go
		}},
		// At the times set on Help, read again as they change.
		{Name: "Morning brief", Next: s.agenda.BriefNext, On: func() bool { return cfg().Brief.At != "" }, Run: func(_ context.Context, now time.Time) error {
			s.agenda.BriefIfDue(now) // agenda/brief.go
			return nil
		}},
		{Name: "Weekly review ready", Next: s.agenda.ReviewNext, On: func() bool { return cfg().Review.On != "" }, Run: func(_ context.Context, now time.Time) error {
			s.agenda.ReviewIfDue(now) // agenda/review_day.go
			return nil
		}},
		{Name: "Renewals, returns and warranties said ahead", Every: time.Hour, Run: func(_ context.Context, now time.Time) error {
			s.agenda.RenewalsIfDue(now)  // agenda/renewals.go
			s.agenda.PurchasesIfDue(now) // agenda/purchases.go
			return nil
		}},
		{Name: "Answers to what you asked other Sameways", Every: 5 * time.Minute, Wait: true, Run: func(ctx context.Context, _ time.Time) error {
			return s.app.Chat.FollowSent(ctx) // chat/asks.go
		}},
		{Name: "Search by meaning kept current", Every: 2 * time.Minute, Run: func(ctx context.Context, _ time.Time) error {
			return s.refreshMeaning(ctx) // search_meaning.go: when an embedding model is here
		}},
		{Name: "Telegram messages answered", Every: time.Second, Wait: true, On: s.channels.HasBot, Run: s.KeepTelegram}, // channels/telegram.go: waits for news each look
		{Name: "Payments followed until paid", Every: 5 * time.Minute, Wait: true, On: s.hasStripe, Run: func(ctx context.Context, _ time.Time) error {
			return s.app.Chat.FollowPayments(ctx) // chat/payments.go
		}},
		{Name: "What time brought to match an action set off", Every: 5 * time.Minute, Run: func(_ context.Context, now time.Time) error {
			return s.app.Automate.TimePassed(now) // automate/time_passes.go
		}},
		{Name: "Events that ended marked over", Every: 5 * time.Minute, Run: func(_ context.Context, now time.Time) error {
			return s.app.Chat.MarkOver(now) // chat/event_over.go
		}},
		{Name: "Email read from the mailbox", Every: 5 * time.Minute, Wait: true, On: s.inbox.MailConnected, Run: func(ctx context.Context, _ time.Time) error {
			c, cancel := context.WithTimeout(ctx, 2*time.Minute)
			defer cancel()
			_, err := s.inbox.ReadMail(c) // inbox/mail_in.go: when connected
			return err
		}},
		{Name: "Answers waited on marked late", Every: time.Hour, Run: func(_ context.Context, now time.Time) error {
			return s.inbox.MarkLate(now) // inbox/late.go
		}},
	}
	return append(jobs, s.WriteDownJobs()...) // media/hostwrite.go
}
