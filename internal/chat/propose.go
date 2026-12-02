package chat

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/tristanlawrenceguy/sameway/internal/llm"
	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/store"
	"github.com/tristanlawrenceguy/sameway/internal/trim"
)

// A proposal is how the assistant asks instead of acting. It stores the tool
// call it would have made; accepting runs that call through exactly the same
// code the assistant's own tool calls take, so there is no second path that
// could behave differently from the one under test.

// proposals lists the questions still waiting for an answer, oldest first.
func (s *Service) Proposals() []*store.Record {
	if _, ok := s.Store.Types().Get(records.ProposalType); !ok {
		return nil
	}
	recs, err := s.Store.List(records.ProposalType, store.ListOptions{OrderBy: "created_at"})
	if err != nil {
		return nil
	}
	var out []*store.Record
	for _, r := range recs {
		if by, _ := r.Fields["by_action"].(string); r.Fields["state"] == "pending" && by == "" {
			out = append(out, r)
		}
	}
	return out
}

// Suggestions are what actions suggested and wait for the person, newest
// first: apart from the conversation's questions, each answered on its own
// (automate/suggest.go).
func (s *Service) Suggestions() []*store.Record {
	if _, ok := s.Store.Types().Get(records.ProposalType); !ok {
		return nil
	}
	recs, err := s.Store.List(records.ProposalType, store.ListOptions{OrderBy: "created_at", Desc: true})
	if err != nil {
		return nil
	}
	var out []*store.Record
	for _, r := range recs {
		if by, _ := r.Fields["by_action"].(string); r.Fields["state"] == "pending" && by != "" {
			out = append(out, r)
		}
	}
	return out
}

// propose records a question rather than making the change.
func (s *Service) propose(summary string, action map[string]any) toolResult {
	if _, ok := s.Store.Types().Get(records.ProposalType); !ok {
		return fail("this workspace has no proposal type, so changes cannot be offered for approval; make the change directly or run `sameway init --force`")
	}
	summary = strings.TrimSpace(summary)
	if summary == "" {
		return fail("a proposal needs a summary: the question to put to the person")
	}
	tool, _ := action["tool"].(string)
	if !proposable[tool] {
		return fail("proposals can only carry %s", strings.Join(proposableNames(), ", "))
	}
	rec, err := s.put(records.Op{Type: records.ProposalType, After: map[string]any{"summary": summary, "action": action, "state": "pending"}})
	if err != nil {
		return fail("could not save the proposal: %v", err)
	}
	return toolResult{
		text:   "asked the person: " + summary + " (proposal " + rec.ID + ", nothing has changed yet)",
		change: &records.Change{Action: "proposed", ID: rec.ID, Detail: trim.Line(summary, 80)},
	}
}

// proposeByModel is propose_change: a question in the model's own words.
// It asks only about the canvas. What cannot be taken back is asked by
// Sameway, in words the code writes, when the tool itself is called: a
// question carrying a setting or a command under a summary the model wrote
// would be answered for something other than what it said.
func (s *Service) proposeByModel(summary string, raw json.RawMessage) toolResult {
	var action map[string]any
	json.Unmarshal(raw, &action)
	delete(action, "summary")
	if tool, _ := action["tool"].(string); !modelProposable[tool] {
		return fail("propose_change carries only add_component, update_component, remove_component or remove_canvas; for anything else call the tool itself, and Sameway asks the person first when it must")
	}
	// A block that could not be shown is not put to the person: their Yes
	// would only find it refused.
	if bad := s.proposedBlock(action); bad != nil {
		return fail("nothing asked: %s", bad.text)
	}
	return s.propose(summary, action)
}

// proposedBlock checks the block a question would add or change, as the
// tool itself will when the person says yes.
func (s *Service) proposedBlock(action map[string]any) *toolResult {
	props, _ := action["props"].(map[string]any)
	if props == nil {
		return nil
	}
	name, _ := action["component"].(string)
	if action["tool"] == "update_component" {
		id, _ := action["id"].(string)
		rec, err := s.Store.Get(records.BlockType, id)
		if err != nil {
			return nil // said when it runs, as ever
		}
		name, _ = rec.Fields["component"].(string)
	}
	name = strings.ToLower(strings.TrimSpace(name))
	c, ok := s.Registry.Get(name)
	if !ok {
		return nil
	}
	tool, _ := action["tool"].(string)
	_, bad := s.writable(tool, c, props)
	return bad
}

// proposable are the tools a proposal may carry. Asking to ask, or asking to
// clear everything, is not a question worth deferring.
var proposable = map[string]bool{
	"add_component": true, "update_component": true, "remove_component": true, "remove_canvas": true,
	// accept_action is what a person's Yes does to a command action: it is
	// accepted for good, then run.
	"accept_action": true,
	// run_held is Run it on an action held for a part read unsure
	// (automate/unclear.go).
	"run_held": true,
	// What cannot be taken back is asked first, by the code: see consent.go.
	"run_action": true, "set_setting": true, "let_in": true, "change_field": true,
	// create_record is what an action suggests (automate/suggest.go), in
	// words Sameway writes: a record made with the person's yes.
	"create_record": true,
	// update_record is what one suggests for a record already kept: a new
	// price for a subscription (automate/suggest_same.go).
	"update_record": true,
	// delete_record is what the assistant asks before deleting what the
	// person did not ask it to (delete_record.go).
	"delete_record": true,
	// What goes to or from someone else's Sameway is asked first (ask_someone.go, enquiry.go).
	"ask_someone": true, "let_ask": true, "answer_enquiry": true, "ask_page": true,
	// An email speaks for the owner and cannot be unsent (send_email.go).
	"send_email": true,
	// A link to pay the owner is made with their yes (payments.go).
	"payment_link": true,
	// A phone call speaks for the owner and cannot be taken back (phone_ask.go).
	"phone_to_ask": true,
	// The file at a web address is asked for with their yes (keep_link.go).
	"keep_link": true,
	// An answer to a request with the owner's own words, sent where it was asked (answer_request.go).
	"answer_request": true,
}

// modelProposable are the calls the model may carry in a question of its
// own wording: changes to the canvas, which are also undoable.
var modelProposable = map[string]bool{"add_component": true, "update_component": true, "remove_component": true, "remove_canvas": true}

// answering lets one answer at a time through, so a question answered Yes
// and No at once, or sent twice, is answered once: the second finds it
// answered, rather than running while the first still runs.
var answering sync.Mutex

func proposableNames() []string {
	out := make([]string, 0, len(proposable))
	for k := range proposable {
		out = append(out, k)
	}
	sortStrings(out)
	return out
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

// Accept runs a pending proposal and records who agreed to it.
func (s *Service) Accept(id string) error {
	if s.inAnswer { // a yes that answers another, already one at a time
		return s.accept(id)
	}
	answering.Lock()
	defer answering.Unlock()
	return s.accept(id)
}

func (s *Service) accept(id string) error {
	rec, err := s.Store.Get(records.ProposalType, id)
	if err != nil {
		return err
	}
	if rec.Fields["state"] != "pending" {
		return errors.New("that question has already been answered")
	}
	action, _ := rec.Fields["action"].(map[string]any)
	tool, _ := action["tool"].(string)
	if !proposable[tool] {
		return fmt.Errorf("this proposal carries an action that cannot be run: %q", tool)
	}
	args, err := json.Marshal(action)
	if err != nil {
		return err
	}
	in := *s
	in.inAnswer = true // what it runs may answer another (answer_request)
	result := in.runAgreed(llm.ToolCall{Name: tool, Args: args})
	if result.isErr {
		return errors.New(result.text)
	}
	done := map[string]any{"state": "accepted"}
	if c := result.change; c != nil && c.ID != "" && c.Component != "" {
		done["made"] = c.Component + "/" + c.ID // what a suggestion became, for its action to learn from
	}
	if _, err := records.ApplyOps(s.Store, records.Op{Type: records.ProposalType, ID: id, After: done}); err != nil { // heard, so an action may wait for an answer
		return err
	}
	// The assistant made the change, but the person is why it happened.
	summary, _ := rec.Fields["summary"].(string)
	s.byPerson(records.Change{Action: "agreed to", Detail: trim.Line(summary, 80)})
	if result.change != nil {
		records.Record(s.Store, "assistant", *result.change)
	}
	// A tool that made several changes, such as a command that also put
	// its answer on the canvas, is logged as the person's: they said yes.
	for i := range result.changes {
		s.byPerson(result.changes[i])
	}
	s.tellAsker(rec, true) // request_answer.go
	s.offerAlways(rec)     // always_offer.go: the owner's answers, for good
	return nil
}

// Dismiss answers no. Nothing changes except the question going away.
func (s *Service) Dismiss(id string) error {
	if s.inAnswer {
		return s.dismiss(id)
	}
	answering.Lock()
	defer answering.Unlock()
	return s.dismiss(id)
}

func (s *Service) dismiss(id string) error {
	rec, err := s.Store.Get(records.ProposalType, id)
	if err != nil {
		return err
	}
	if rec.Fields["state"] != "pending" {
		return errors.New("that question has already been answered")
	}
	if _, err := records.ApplyOps(s.Store, records.Op{Type: records.ProposalType, ID: id, After: map[string]any{"state": "dismissed"}}); err != nil {
		return err
	}
	summary, _ := rec.Fields["summary"].(string)
	s.byPerson(records.Change{Action: "declined", Detail: trim.Line(summary, 80)})
	s.tellAsker(rec, false) // request_answer.go
	return nil
}
