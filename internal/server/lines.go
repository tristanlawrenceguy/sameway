package server

import (
	"strings"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/chat"
	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/schema"
	"github.com/tristanlawrenceguy/sameway/internal/store"
	"github.com/tristanlawrenceguy/sameway/internal/when"
)

// One change, one way of saying it. The activity log and the Changes made
// list under a reply both show a change as the event component, from the
// props line builds, and line says it through records.Say: so a wording fixed
// here is fixed in both, and the same change reads the same in both.

// line is one log entry as the event component shows it: who, the words,
// where it leads, and Undo while it can still be undone. The page it is
// on gives from, where Undo returns: the event, or the message around it.
// canUndo false leaves Undo out whatever the entry.
func (s *Server) line(r *store.Record, canUndo bool) map[string]any {
	props := map[string]any{"actor": r.Fields["actor"]}
	// Where it was done from, when not here, as the log's own summary says.
	if via, _ := r.Fields["via"].(string); via != "" && !strings.HasPrefix(via, "through ") {
		props["via"] = "on " + via
	}
	if who, person := s.whoDid(r); who != "" {
		props["who"], props["person"] = who, person
	}
	// An agent by the name it gave and how it came in, as the summary says
	// it: Claude Code (through MCP).
	if r.Fields["actor"] == records.ActorAgent {
		by, _ := r.Fields["by"].(string)
		via, _ := r.Fields["via"].(string)
		props["who"] = records.AgentWho(by, via)
	}
	href := s.hrefFor(r)
	s.say(props, r.Fields, href)
	if canUndo && s.app.Records.Undoable(r) {
		props["undo"] = "/activity/" + r.ID + "/undo"
	}
	return props
}

// say puts a change's words and its link into an event's props.
func (s *Server) say(props, fields map[string]any, href string) {
	w := records.Say(s.app.Store, fields)
	props["action"] = w.Action
	// An undo is its verb, a colon the event adds, and what it took back.
	if undoes, _ := fields["undoes"].(string); undoes != "" {
		props["undoes"] = true
	}
	if w.Target != "" {
		if t, ok := s.app.Types.Get(w.Target); ok {
			props["target"] = t.DisplayLabel(false)
		} else {
			props["target"] = schema.Words(w.Target)
		}
	}
	detail := w.Detail

	// Resolve raw type identifiers in activity detail to readable names.
	if w.Target == "type" {
		detail = schema.DisplayName(w.Detail)
	}

	// Resolve raw database IDs in detail to readable titles so the log never
	// shows identifiers. This covers records created without a title (where
	// recordTitle falls back to id) and old entry entries that stored just
	// the id as detail. It also resolves "record" component blocks whose
	// Summarise produced "<type> <id>" from an unresolved record reference.
	if w.Detail != "" {
		targetID, _ := fields["target_id"].(string)

		// Case A: detail is exactly the target_id (content records created
		// without a title). Resolve to readable title.
		if targetID != "" && w.Detail == targetID {
			if t, ok := s.app.Types.Get(w.Target); ok {
				if rec, err := s.app.Store.Get(t.Name, targetID); err == nil {
					if title := s.title(t, rec); title != "" {
						detail = title
					}
				}
			}
		}

		// Case B: "record" component whose Summarise produced "<type> <id>".
		// Replace the generic "record" target with the actual content type
		// name and resolve the id to a title.
		if w.Target == "record" && strings.Contains(w.Detail, " ") {
			parts := strings.SplitN(w.Detail, " ", 2)
			refType := parts[0]
			refID := parts[1]
			if refType != "" && refID != "" {
				if t, ok := s.app.Types.Get(refType); ok {
					props["target"] = t.DisplayLabel(false)
				} else {
					props["target"] = schema.Words(refType)
				}
				if t, ok := s.app.Types.Get(refType); ok {
					if rec, err := s.app.Store.Get(t.Name, refID); err == nil {
						if title := s.title(t, rec); title != "" {
							detail = title
						}
					}
				}
			}
		}
	}

	// Transform old machine-readable habit status phrases in reminder ring
	// entries to human-readable equivalents. Only applies when the action is
	// "rang" on a reminder component, so /today and detail pages are not
	// affected (they use the now-fixed track/words.go output).
	if w.Action == "rang" && w.Target == "reminder" {
		detail = sayHabitStatus(detail)
	}

	if detail != "" {
		props["detail"] = detail
	}
	if href != "" {
		props["href"] = href
	}
}

// receipt is what a reply changed, as the message's Changes made list
// shows it: each change as its log entry says it, the same line as on
// /activity. Undo is offered only under the newest reply (latest), where
// undo is a moment; older receipts keep their links, and the log keeps
// the control. A change with no entry in the log, from before there was
// one, is said from what the reply stored.
func (s *Server) receipt(changes any, latest bool) []any {
	list, _ := changes.([]any)
	out := make([]any, 0, len(list))
	for _, item := range list {
		c, ok := item.(map[string]any)
		if !ok {
			continue
		}
		stored, _ := c["href"].(string)
		if id, _ := c["activity"].(string); id != "" {
			if entry, err := s.app.Store.Get(records.ActivityType, id); err == nil {
				props := s.line(entry, latest)
				// A change to a kind, not one thing, such as a field added
				// to notes, has no id the log can follow; its page is the
				// one the reply kept.
				if tid, _ := entry.Fields["target_id"].(string); props["href"] == nil && tid == "" && stored != "" {
					s.say(props, entry.Fields, stored)
				}
				out = append(out, props)
				continue
			}
		}
		props := map[string]any{"actor": "assistant"}
		s.say(props, c, stored)
		out = append(out, props)
	}
	return out
}

// messageProps is one message as the chat shows it, whether the page was
// loaded or the message arrived live, so the two are the same HTML.
// latest is the newest message, whose receipt can offer Undo.
func (s *Server) messageProps(m *store.Record, from string, latest bool) map[string]any {
	content := m.Fields["content"]
	if role, _ := m.Fields["role"].(string); role == "error" {
		content = chat.SanitizeError(content.(string))
	}
	props := map[string]any{
		"role": m.Fields["role"], "content": content, "id": "msg-" + m.ID, "from": from,
		"time": when.Sent(m.CreatedAt, s.now(), s.h24()), "datetime": m.CreatedAt.UTC().Format(time.RFC3339),
		"changes": s.receipt(m.Fields["changes"], latest),
	}
	if fileID, _ := m.Fields["file"].(string); fileID != "" {
		props["attachment"] = s.attachment(fileID)
	}
	if latest && replyUndos(props["changes"].([]any)) != nil { // undo_reply.go
		props["undoAll"] = "/chat/" + m.ID + "/undo"
	}
	return props
}

// sayHabitStatus converts old machine-readable habit status phrases in
// reminder ring entries into human-readable equivalents matching what
// appears on habit pages and /today. The nudges path used to store raw
// track.Progress output as detail; this fixes the display only.
func sayHabitStatus(detail string) string {
	// "not yet so far" → "not logged yet" (suffix check first, more specific)
	if strings.HasSuffix(detail, ": not yet so far") {
		return strings.TrimSuffix(detail, ": not yet so far") + ": not logged yet"
	}
	// ", still going, not yet so far" → "not logged yet" (suffix check, most specific)
	if strings.HasSuffix(detail, ", still going, not yet so far") {
		return strings.TrimSuffix(detail, ", still going, not yet so far") + ": not logged yet"
	}
	// "Habit name: X of Y units so far" → strip the entire count portion.
	// Find the last colon-space before "so far"; everything after it is machine
	// status text to discard. The part before that colon is the habit name.
	if i := strings.LastIndex(detail, ": "); i != -1 {
		suffix := detail[i+2:] // everything after the last ": "
		if strings.HasSuffix(suffix, " so far") {
			return detail[:i] + ": not logged yet"
		}
	}
	return detail
}
