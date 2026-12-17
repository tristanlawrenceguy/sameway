// Package llm is a small provider-neutral chat interface with tool calling.
//
// Two providers ship: "openai" speaks the OpenAI-compatible chat completions
// API used by Ollama, LM Studio, llama.cpp, OpenRouter, and OpenAI itself;
// "anthropic" uses the official Anthropic SDK. The chat package drives the
// tool loop, so providers only translate one request and one response.
package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Role of a message in the conversation.
type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

// Message is one turn. An assistant turn may carry tool calls; a tool turn
// carries the results for them.
type Message struct {
	Role        Role
	Content     string
	ToolCalls   []ToolCall
	ToolResults []ToolResult
	// Images are pictures that come with a person's turn, for a model
	// that can see.
	Images []Image
}

// Image is one picture: its type (image/jpeg, image/png, image/gif or
// image/webp) and its bytes.
type Image struct {
	Type string
	Data []byte
}

// ToolCall is a request from the model to run a tool.
type ToolCall struct {
	ID   string
	Name string
	Args json.RawMessage
}

// ToolResult is what a tool returned for one call.
type ToolResult struct {
	CallID  string
	Content string
	IsError bool
}

// Tool describes a callable tool with a JSON Schema for its input.
type Tool struct {
	Name        string
	Description string
	Schema      map[string]any
}

// Request is one model call.
type Request struct {
	System    string
	Messages  []Message
	Tools     []Tool
	MaxTokens int
	// Effort is how long a model that thinks may think first: "none" for
	// a narrow question answered in a line (triage), where a small model
	// on this computer otherwise spent its whole answer thinking. Empty
	// leaves it to the model. A model server takes it as reasoning_effort.
	Effort string
	// For is whom the turn works for when it is not the workspace's owner,
	// as JSON, for a program that runs the tools itself over MCP: its MCP
	// server works with their permissions (command_mcp.go). Empty is the
	// owner.
	For string
	// On is the tab the person is looking at, as a canvas id, "" for Home,
	// for a program that runs the tools itself: its MCP server puts new
	// blocks there, as the tools here do (command_mcp.go).
	On string
}

// Response is the model's reply: text, tool calls, or both.
type Response struct {
	Text       string
	ToolCalls  []ToolCall
	StopReason string
}

// Provider is implemented by each backend.
type Provider interface {
	Name() string
	Complete(ctx context.Context, req Request) (*Response, error)
}

// Config is the llm section of workspace.yaml.
type Config struct {
	// Provider is "openai" (any OpenAI-compatible server), "anthropic", or "none".
	Provider string `yaml:"provider" json:"provider"`
	// BaseURL for openai providers, for example http://localhost:11434/v1.
	BaseURL string `yaml:"base_url,omitempty" json:"base_url,omitempty"`
	Model   string `yaml:"model" json:"model"`
	// APIKeyEnv names the environment variable holding the key. Keys never
	// live in workspace.yaml because that file is shared.
	APIKeyEnv string `yaml:"api_key_env,omitempty" json:"api_key_env,omitempty"`
	MaxTokens int    `yaml:"max_tokens,omitempty" json:"max_tokens,omitempty"`
	// Command is the command line for provider "command": a program on
	// this machine the person is signed in to, with {prompt}, {system},
	// {mcp} and {model} as its arguments. Provider "claude-code" fills it
	// in. Field names the JSON field that holds the reply, if any.
	Command string `yaml:"command,omitempty" json:"command,omitempty"`
	Field   string `yaml:"field,omitempty" json:"field,omitempty"`
	// Workspace and Executable are set by the app, not the file: what the
	// program's MCP configuration points at.
	Workspace  string `yaml:"-" json:"-"`
	Executable string `yaml:"-" json:"-"`
	// Keys is the keys file a pasted key is read from, set by the app.
	Keys Keys `yaml:"-" json:"-"`
	// KeyCheck is where a saved key is asked about, set by the app.
	KeyCheck KeyCheck `yaml:"-" json:"-"`
}

// ErrNotConfigured is returned by New when provider is "none" or empty.
var ErrNotConfigured = errors.New("no model configured: set llm.provider in workspace.yaml")

// New builds a provider from config.
func New(cfg Config) (Provider, error) {
	if cfg.MaxTokens == 0 {
		cfg.MaxTokens = 4096
	}
	key := ""
	if cfg.APIKeyEnv != "" {
		key = cfg.Keys.Get(cfg.APIKeyEnv) // keys.go
	}
	switch strings.ToLower(cfg.Provider) {
	case "", "none":
		return nil, ErrNotConfigured
	case "openai", "openai-compatible", "ollama", "lmstudio", "openrouter":
		if cfg.Model == "" {
			return nil, errors.New("llm.model is required")
		}
		base := cfg.BaseURL
		if base == "" {
			base = "http://localhost:11434/v1"
		}
		return &OpenAI{BaseURL: strings.TrimRight(base, "/"), Model: cfg.Model, APIKey: key, MaxTokens: cfg.MaxTokens}, nil
	case "anthropic":
		model := cfg.Model
		if model == "" {
			model = "claude-opus-5"
		}
		return NewAnthropic(model, key, cfg.MaxTokens), nil
	case "command", "claude-code":
		c := Presets[strings.ToLower(cfg.Provider)]
		if cfg.Command != "" {
			c.Template = cfg.Command
		}
		if cfg.Field != "" {
			c.Field = cfg.Field
		}
		c.Model, c.Workspace, c.Executable = cfg.Model, cfg.Workspace, cfg.Executable
		if c.Label == "" {
			c.Label = "command"
		}
		if strings.TrimSpace(c.Template) == "" {
			return nil, errors.New("llm.command is required for provider command: the program to run, with {prompt} where the conversation goes")
		}
		return &c, nil
	}
	return nil, fmt.Errorf("unknown llm.provider %q (use openai, anthropic, or none)", cfg.Provider)
}
