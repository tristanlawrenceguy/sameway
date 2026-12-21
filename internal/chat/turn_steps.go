package chat

import (
	"errors"
	"fmt"
	"strings"

	"github.com/tristanlawrenceguy/sameway/internal/llm"
	"github.com/tristanlawrenceguy/sameway/internal/records"
)

// The steps of a turn that sendTurn (chat.go) takes in order: the
// person's message heard, and each round of the model's tool calls run.

// hear takes what the person said on a canvas: checked, kept as their
// message and told to whoever follows the turn. It returns the words as
// kept, a file alone given a few.
func (s *Service) hear(canvas, text, fileID string, on func(Event)) (string, error) {
	if !s.HasCanvas(canvas) {
		return "", fmt.Errorf("there is no canvas %q", canvas)
	}
	s.current = canvas
	text = strings.TrimSpace(text)
	if text == "" && fileID != "" {
		text = "Here is a file."
	}
	if text == "" {
		return "", errors.New("message is empty")
	}
	fields := map[string]any{"role": "user", "content": text}
	if fileID != "" {
		fields["file"] = fileID
	}
	mine, err := s.message(fields)
	if err != nil {
		return "", err
	}
	if on != nil {
		on(Event{Kind: "said", ID: mine.ID})
	}
	return text, nil
}

// runCalls runs the tools the model called, in order, and returns their
// results as the message that answers them. What each changed and how it
// was used are added to changes and tools, and told as they happen.
func (s *Service) runCalls(calls []llm.ToolCall, on func(Event), changes *[]records.Change, tools *[]map[string]any) llm.Message {
	results := llm.Message{Role: llm.RoleTool}
	for _, call := range calls {
		if on != nil {
			label, aim := s.doing(call)
			on(Event{Kind: "tool", Tool: call.Name, Label: label, Aim: aim})
		}
		r := s.run(call)
		results.ToolResults = append(results.ToolResults, llm.ToolResult{CallID: call.ID, Content: r.text, IsError: r.isErr})
		*tools = append(*tools, used(call, r))
		if r.change != nil {
			*changes = append(*changes, *r.change)
		}
		*changes = append(*changes, r.changes...)
		if on != nil {
			if r.change != nil {
				on(Event{Kind: "change", Change: r.change})
			}
			for i := range r.changes {
				on(Event{Kind: "change", Change: &r.changes[i]})
			}
		}
	}
	return results
}
