package inbox

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"html/template"
	"log"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/chat"
	"github.com/tristanlawrenceguy/sameway/internal/convert"
	"github.com/tristanlawrenceguy/sameway/internal/mailin"
	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/schema"
	"github.com/tristanlawrenceguy/sameway/internal/ui"
	"github.com/tristanlawrenceguy/sameway/internal/web"
	"github.com/tristanlawrenceguy/sameway/internal/when"
)

// Email in: what comes by email (a booking, a bill, a note to self) was
// copied over by hand or forgotten. Now the owner connects their mailbox
// once with an app password, and mail they send or forward to their
// +sameway address, or move to a folder called Sameway, becomes a note
// tagged to sort. Today lists them, each a press from being a task or
// done with; the assistant finds them like any note. The password stays
// in the keys file beside the model's, never in the workspace.

// mailLock is the key of the store's lock on reading its mailbox: one
// read at a time, the one on connecting and the job's alike, and two
// workspaces open side by side never wait on each other.
type mailLock struct{}

func mailKey(user string) string { return "SAMEWAY_MAIL_PASSWORD " + strings.ToLower(user) }

// MailConnected says whether a mailbox is connected.
func (s *Service) MailConnected() bool { _, ok := s.mailAccount(); return ok }

// mailAccount is the mailbox connected, if any.
func (s *Service) mailAccount() (mailin.Account, bool) {
	var a mailin.Account
	if json.Unmarshal([]byte(s.app.Store.Meta("mail:account")), &a) != nil || a.User == "" {
		return a, false
	}
	a.Password = s.keys().Get(mailKey(a.User))
	a.Insecure = mailInsecure
	return a, a.Password != ""
}

// MailFrom is the address of the connected mailbox that Sameway reads,
// "" when there is none: its +sameway address where the service has one,
// so what comes back to an invitation sent from it is read here.
func (s *Service) MailFrom() string {
	a, ok := s.mailAccount()
	if !ok {
		return ""
	}
	if storyFor(a.User).Plus { // mail_stories.go
		return mailin.PlusAddress(a.User)
	}
	return a.User
}

// SendMail sends one email from the connected mailbox (mailin/send.go),
// asking for answers at the address Sameway reads, and gives its name.
func (s *Service) SendMail(m chat.Outgoing) (string, error) {
	a, ok := s.mailAccount()
	if !ok {
		return "", errors.New("no mailbox is connected: connect one on Email in")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	back := ""
	if from := s.MailFrom(); from != a.User {
		back = from
	}
	id, err := mailin.Send(ctx, a, mailin.Outgoing{To: m.To, Subject: m.Subject, Text: m.Text, Calendar: m.Calendar, ReplyTo: back, Refs: m.Refs, Auto: m.Auto})
	if err == nil {
		s.app.Store.SetMeta(gotKey(strings.Trim(id, "<>")), "1") // kept by whoever sent it, not again from Sent
	}
	return id, err
}

// mailInsecure lets a test read from a mail server without TLS.
var mailInsecure = false

// gotKey is the store's note that an email came in, by its id hashed.
func gotKey(id string) string {
	h := sha256.Sum256([]byte(id))
	return "mail:got:" + hex.EncodeToString(h[:])
}

func (s *Service) mailPage(w http.ResponseWriter, r *http.Request) {
	esc := template.HTMLEscapeString
	var b strings.Builder
	if a, ok := s.mailAccount(); ok {
		b.WriteString(`<p>Connected to ` + esc(a.User) + `. ` + sendTo(a.User) + ` It comes in within five minutes and is sorted for you on Today. Nothing in your mailbox is marked read, moved or deleted.</p>`) // mail_stories.go
		if at := s.app.Store.Meta("mail:checked"); at != "" {
			b.WriteString(`<p class="sw-small sw-muted">Last looked: ` + esc(at) + `</p>`)
		}
		b.WriteString(string(s.Form(ui.Form{Action: "/mail/off", Button: &ui.Button{Label: "Stop reading my email", Variant: ui.Secondary}})))
		s.Page(w, r, "Email in", template.HTML(b.String()), web.PageOptions{})
		return
	}
	b.WriteString(s.mailStoryPage(r)) // mail_stories.go
	s.Page(w, r, "Email in", template.HTML(b.String()), web.PageOptions{Lede: "Mail you forward becomes notes and tasks."})
}

func (s *Service) mailConnect(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	user := strings.ToLower(strings.TrimSpace(r.PostForm.Get("user")))
	pass := strings.ReplaceAll(strings.TrimSpace(r.PostForm.Get("password")), " ", "") // Gmail shows it in fours
	host := strings.TrimSpace(r.PostForm.Get("host"))
	if host == "" {
		host = mailin.Host(user)
	}
	if host == "" || pass == "" {
		s.Failed(w, r, "Not connected", errors.New("give your email address and an app password"), "/mail")
		return
	}
	a := mailin.Account{Host: host, User: user, Password: pass, Insecure: mailInsecure}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	if err := mailin.Check(ctx, a); err != nil {
		s.Failed(w, r, "Not connected", err, "/mail")
		return
	}
	if err := s.keys().Save(mailKey(user), pass); err != nil {
		s.Failed(w, r, "Not connected", errors.New("the password could not be kept: "+err.Error()), "/mail")
		return
	}
	raw, _ := json.Marshal(a)
	s.app.Store.SetMeta("mail:account", string(raw))
	s.SetUpSorting() // classify_today.go
	s.app.Store.SetMeta("mail:marks", "")
	n, _ := s.ReadMail(ctx)
	said := "Move mail to the Sameway folder, made in your mailbox just now, and it comes in as a note."
	if storyFor(user).Plus { // mail_stories.go
		said = "Send or forward mail to " + mailin.PlusAddress(user) + " and it comes in as a note."
	}
	if n > 0 {
		said += " " + schema.Count(n, "email") + " from the last week came in already."
	}
	s.Tell(w, r, web.Outcome{Title: "Email connected", Text: said}, "/mail")
}

func (s *Service) mailOff(w http.ResponseWriter, r *http.Request) {
	if a, ok := s.mailAccount(); ok {
		s.keys().Save(mailKey(a.User), "")
	}
	s.app.Store.SetMeta("mail:account", "")
	s.Tell(w, r, web.Outcome{Title: "Email no longer read", Text: "The notes that came in stay."}, "/mail")
}

// ReadMail brings in the new mail as notes, and says how many.
func (s *Service) ReadMail(ctx context.Context) (int, error) {
	a, ok := s.mailAccount()
	if !ok {
		return 0, nil
	}
	mu := s.app.Store.Keep(mailLock{}, func() any { return new(sync.Mutex) }).(*sync.Mutex)
	mu.Lock()
	defer mu.Unlock()
	s.SortPaidAgain() // paid_again.go: sorting set up before it was
	marks := map[string]mailin.Mark{}
	json.Unmarshal([]byte(s.app.Store.Meta("mail:marks")), &marks)
	mails, marks, err := mailin.New(ctx, a, marks, func(refs []string) bool { return s.threadOf(refs) != "" })
	sort.SliceStable(mails, func(i, j int) bool { return mails[i].Date.Before(mails[j].Date) }) // a reply after what it answers
	raw, _ := json.Marshal(marks)
	s.app.Store.SetMeta("mail:marks", string(raw))
	s.app.Store.SetMeta("mail:checked", s.Now().Format("2 Jan 15:04"))
	n := 0
	for _, m := range mails {
		key := gotKey(m.ID)
		if s.app.Store.Meta(key) != "" {
			continue
		}
		// An answer to an invitation, from the one who answers as their
		// mail server vouched; any other is mail to sort, for the owner.
		if answers := convert.Answers(m.Calendar); len(answers) > 0 && m.Verified {
			s.app.Chat.InvitationAnswered(answers, m.From) // chat/invitations.go: an answer, not mail to sort
			s.app.Store.SetMeta(key, "1")
			continue
		}
		if s.mailNote(m, a.User) == nil {
			s.app.Store.SetMeta(key, "1")
			n++
			// An answer in a conversation Sameway began, or mail from
			// someone let in here, is answered in its thread with the
			// writer's reach (chat/email_conversation.go); never one sent
			// by a machine.
			// An invitation is a request for the owner's yes, answered as
			// a calendar answers (chat/invited.go), not a conversation.
			if root := s.app.Chat.ThreadOf(m.ID); root != "" && !m.Sent && s.app.Chat.Invited(m.Calendar, m.From, root, a.User) {
				continue
			}
			if root := s.app.Chat.Answers(m.ID, m.Refs, m.From, m.Verified); root != "" && !m.Sent && !m.Auto {
				if err := s.app.Chat.AnswerMail(ctx, root, m.Verified); err != nil {
					log.Printf("mail: could not answer in a conversation: %v", err)
				}
			}
		}
	}
	return n, err
}

// mailNote is one email as a note to sort, its files kept beside it.
func (s *Service) mailNote(m mailin.Mail, mailbox string) error {
	who := records.Who{Actor: "system", Via: "from email"}
	text := m.Text
	if h := m.HTML(); h != "" {
		text, _ = convert.HTMLToMarkdown(h)
		text = mailin.NoRemotePictures(text) // parse.go: no spy pixels
	}
	parts := []string{"From " + m.From + ", " + m.Date.In(s.Now().Location()).Format("Mon 2 Jan 2006 15:04")}
	if t := strings.TrimSpace(text); t != "" {
		parts = append(parts, clip(t, 40000))
	}
	for _, f := range m.Files {
		if f.Data == nil {
			parts = append(parts, f.Name+" (too large to keep)")
			continue
		}
		rec, path, err := s.Media().KeepFile(who, bytes.NewReader(f.Data), f.Name, "", "")
		if err != nil {
			continue
		}
		s.Media().ReadKept(rec.ID, f.Name, path, false)
		name, _ := rec.Fields["title"].(string)
		parts = append(parts, "["+name+"](/t/"+records.FileType+"/"+rec.ID+")")
	}
	title := strings.Join(strings.Fields(m.Subject), " ")
	if title == "" {
		title = "Email from " + m.From
	}
	// An email is a record of its own, so one coming in can set off any
	// action (when added, what email); a workspace from before has notes.
	if t, ok := s.app.Types.Get("email"); ok {
		sent := m.Date
		if sent.IsZero() {
			sent = s.Now() // no Date header: when it came
		}
		fields := map[string]any{"subject": clip(title, 300), "from": m.From, "received": when.Store(sent, false), "body": strings.Join(parts[1:], "\n\n")}
		if _, ok := t.Field("mailbox"); ok {
			fields["mailbox"] = mailbox // whose it is, in a household of several mailboxes
		}
		if !m.Sent {
			fields["tags"] = []any{chat.ToSort} // what the person sent is theirs, not to sort
		}
		if _, ok := t.Field("thread"); ok { // mail_threads.go
			fields["message_id"], fields["from_me"] = m.ID, m.Sent
			if root := s.threadOf(m.Refs); root != "" {
				fields["thread"] = root
			}
		}
		rec, _, err := records.WriteKept(s.app.Store, who, "created", "email", "", fields)
		if root, _ := fields["thread"].(string); err == nil && root != "" {
			s.takeTurn(root, rec) // mail_threads.go
		}
		return err
	}
	_, _, err := records.WriteAs(s.app.Store, who, "created", "note", "", map[string]any{
		"title": clip(title, 200), "body": strings.Join(parts, "\n\n"), "tags": []any{"email", chat.ToSort}})
	return err
}

// clip cuts words to n runes, saying where.
func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return strings.TrimSpace(string(r[:n-1])) + "…"
	}
	return s
}

// MailLine is Email in on Help.
func (s *Service) MailLine() string {
	if a, ok := s.mailAccount(); ok {
		return `Email: ` + sendTo(a.User) + ` It is sorted for you on <a class="sw-link" href="/today">Today</a>.` // mail_stories.go
	}
	return `Email: forward a booking, a bill or a note to self and have it here, as a note to sort or a task. <a class="sw-link" href="/mail">Connect your email</a>`
}
