// Package llm talks to AI models: any OpenAI-compatible API by key, or a local AI
// command-line tool (Claude Code, Codex, Gemini CLI, OpenCode) with no key at all.
package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Rajarshi44/touchgrass/internal/outbound"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Provider describes one AI service.
type Provider struct {
	Name     string
	Label    string
	BaseURL  string
	KeyEnv   string
	Model    string // default model
	NeedsKey bool
}

// Providers known to touchgrass. Every one speaks the OpenAI chat-completions format.
var Providers = []Provider{
	{"anthropic", "Anthropic Claude", "https://api.anthropic.com/v1", "ANTHROPIC_API_KEY", "claude-sonnet-5-5", true},
	{"openai", "OpenAI", "https://api.openai.com/v1", "OPENAI_API_KEY", "gpt-4o-mini", true},
	{"gemini", "Google Gemini", "https://generativelanguage.googleapis.com/v1beta/openai", "GEMINI_API_KEY", "gemini-flash-latest", true},
	{"openrouter", "OpenRouter", "https://openrouter.ai/api/v1", "OPENROUTER_API_KEY", "openrouter/auto", true},
	{"groq", "Groq", "https://api.groq.com/openai/v1", "GROQ_API_KEY", "llama-3.3-70b-versatile", true},
	{"deepseek", "DeepSeek", "https://api.deepseek.com/v1", "DEEPSEEK_API_KEY", "deepseek-chat", true},
	{"mistral", "Mistral", "https://api.mistral.ai/v1", "MISTRAL_API_KEY", "mistral-large-latest", true},
	{"xai", "xAI Grok", "https://api.x.ai/v1", "XAI_API_KEY", "grok-3-mini", true},
	{"together", "Together AI", "https://api.together.xyz/v1", "TOGETHER_API_KEY", "meta-llama/Llama-3.3-70B-Instruct-Turbo", true},
	{"fireworks", "Fireworks AI", "https://api.fireworks.ai/inference/v1", "FIREWORKS_API_KEY", "accounts/fireworks/models/llama-v3p3-70b-instruct", true},
	{"ollama", "Ollama (local)", "http://localhost:11434/v1", "", "llama3.2", false},
	{"lmstudio", "LM Studio (local)", "http://localhost:1234/v1", "", "local-model", false},
	{"custom", "Custom OpenAI-compatible", "", "AI_API_KEY", "", false},
}

// LocalTool is an AI command-line tool.
type LocalTool struct {
	Name string
	Args []string // the prompt is sent on stdin
}

// LocalTools are AI command-line tools touchgrass can drive with no API key.
var LocalTools = []LocalTool{
	// They only write. Without tools, a posting that says "open this page" or "run this" has nobody to talk to.
	{"claude", []string{"-p", "--output-format", "text", "--tools", "", "--strict-mcp-config", "--setting-sources", "", "--no-session-persistence", "--disable-slash-commands"}},
	{"codex", []string{"exec", "--sandbox", "read-only", "--skip-git-repo-check", "-"}},
	{"gemini", []string{"-p", ""}},
	{"opencode", []string{"run"}},
}

// ProviderByName finds a provider.
func ProviderByName(name string) (Provider, bool) {
	for _, p := range Providers {
		if p.Name == name {
			return p, true
		}
	}
	return Provider{}, false
}

// Keys holds values from ai-keys.env layered under the real environment.
type Keys map[string]string

// LoadKeys reads KEY=VALUE lines (comments, blank lines, quotes and "export " allowed).
func LoadKeys(paths ...string) Keys {
	k := Keys{}
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			name, val, ok := ParseKeyLine(sc.Text())
			if ok && val != "" {
				if _, set := k[name]; !set {
					k[name] = val
				}
			}
		}
		f.Close()
	}
	return k
}

// ParseKeyLine parses one line of a keys file.
func ParseKeyLine(line string) (name, val string, ok bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return "", "", false
	}
	line = strings.TrimPrefix(line, "export ")
	i := strings.IndexByte(line, '=')
	if i <= 0 {
		return "", "", false
	}
	name = strings.TrimSpace(line[:i])
	val = strings.TrimSpace(line[i+1:])
	if len(val) >= 2 && (val[0] == '"' && val[len(val)-1] == '"' || val[0] == '\'' && val[len(val)-1] == '\'') {
		val = val[1 : len(val)-1]
	} else if j := strings.Index(val, " #"); j >= 0 {
		val = strings.TrimSpace(val[:j])
	}
	return name, val, true
}

// Get returns an environment variable, falling back to the keys file.
func (k Keys) Get(name string) string {
	if v := strings.TrimSpace(os.Getenv(name)); v != "" {
		return v
	}
	return k[name]
}

// Engine is what will answer AI requests.
type Engine struct {
	Kind     string // "api", "tool", or "none"
	Provider Provider
	Model    string
	BaseURL  string
	APIKey   string
	Tool     string // local AI tool binary
	Why      string // how it was chosen, in plain words
	Offer    string // an installed AI tool that waits for the user's yes
}

// Label is a short human description.
func (e Engine) Label() string {
	switch e.Kind {
	case "api":
		return e.Provider.Label + " · " + e.Model
	case "tool":
		return toolName(e.Tool) + ", on this computer"
	}
	return "no AI connected"
}

func toolName(tool string) string {
	switch tool {
	case "claude":
		return "Claude"
	case "codex":
		return "Codex"
	case "gemini":
		return "Gemini"
	}
	return tool
}

// ErrNoEngine means there is no key and no local AI tool.
var ErrNoEngine = errors.New("no AI is connected: add a key to ai-keys.env, install Claude Code / Codex / Gemini CLI, or use touchgrass from your AI tool through MCP (`touchgrass mcp`)")

type askFirst struct{ tool string }

func (e askFirst) Error() string {
	return toolName(e.tool) + " is installed on this computer, but touchgrass asks before it uses your plan there: say yes under Settings, AI (or set ai.provider to " + settingFor(e.tool) + " in touchgrass.yml), or add a key to ai-keys.env"
}
func (askFirst) Unwrap() error { return ErrNoEngine }

// AskFirst is the error for an installed AI tool the user has not agreed to yet.
func AskFirst(tool string) error { return askFirst{tool} }

// settingFor is the name of a tool in the settings.
func settingFor(tool string) string {
	if tool == "gemini" {
		return "gemini-cli"
	}
	return tool
}

// OfferLabel and OfferProvider name the installed tool that waits for a yes, or "".
func (e Engine) OfferLabel() string {
	if e.Offer == "" {
		return ""
	}
	return toolName(e.Offer)
}

func (e Engine) OfferProvider() string { return settingFor(e.Offer) }

// Resolve picks the engine from settings (provider, model, base URL) and keys.
// provider "auto" uses the first key found, then a local AI tool, then local servers are not probed.
func Resolve(provider, model, baseURL string, keys Keys) (Engine, error) {
	provider = strings.ToLower(strings.TrimSpace(provider))
	if v := keys.Get("AI_PROVIDER"); v != "" && (provider == "" || provider == "auto") {
		provider = strings.ToLower(v)
	}
	if model == "" {
		model = keys.Get("AI_MODEL")
	}
	switch provider {
	case "", "auto":
		for _, p := range Providers {
			if p.NeedsKey && keys.Get(p.KeyEnv) != "" {
				return apiEngine(p, model, baseURL, keys, "found "+p.KeyEnv)
			}
		}
		if t := findTool(keys.Get("AI_TOOL")); t != "" {
			return Engine{Kind: "tool", Tool: t, Why: t + " is installed"}, nil
		}
		return Engine{Kind: "none"}, ErrNoEngine
	case "harness":
		return Engine{Kind: "none", Why: "the AI tool you run touchgrass from does the thinking"}, ErrNoEngine
	case "tool", "cli", "claude", "codex", "gemini-cli", "opencode":
		want := keys.Get("AI_TOOL")
		if provider != "tool" && provider != "cli" {
			want = strings.TrimSuffix(provider, "-cli")
		}
		if t := findTool(want); t != "" {
			return Engine{Kind: "tool", Tool: t, Why: "set to " + provider}, nil
		}
		return Engine{Kind: "none"}, fmt.Errorf("no local AI tool found (looked for %s)", toolNames())
	}
	p, ok := ProviderByName(provider)
	if !ok {
		return Engine{Kind: "none"}, fmt.Errorf("unknown AI provider %q", provider)
	}
	if p.NeedsKey && keys.Get(p.KeyEnv) == "" {
		return Engine{Kind: "none"}, fmt.Errorf("%s needs %s in ai-keys.env", p.Label, p.KeyEnv)
	}
	return apiEngine(p, model, baseURL, keys, "set to "+provider)
}

func apiEngine(p Provider, model, baseURL string, keys Keys, why string) (Engine, error) {
	e := Engine{Kind: "api", Provider: p, Model: model, BaseURL: p.BaseURL, Why: why}
	if p.KeyEnv != "" {
		e.APIKey = keys.Get(p.KeyEnv)
	}
	if baseURL != "" {
		e.BaseURL = baseURL
	} else if p.Name == "custom" {
		e.BaseURL = keys.Get("AI_BASE_URL")
	}
	if p.Name == "ollama" && keys.Get("OLLAMA_HOST") != "" {
		e.BaseURL = strings.TrimRight(keys.Get("OLLAMA_HOST"), "/") + "/v1"
	}
	if e.Model == "" {
		e.Model = p.Model
	}
	if e.BaseURL == "" {
		return Engine{Kind: "none"}, errors.New("your own AI server needs its address: give it under Settings, AI (AI_BASE_URL in ai-keys.env, or ai.base_url)")
	}
	if e.Model == "" {
		return Engine{Kind: "none"}, errors.New("your own AI server needs the name of a model: give it under Settings, AI (ai.model or AI_MODEL)")
	}
	return e, nil
}

func toolNames() string {
	var n []string
	for _, t := range LocalTools {
		n = append(n, t.Name)
	}
	return strings.Join(n, ", ")
}

// LookPath is swappable in tests.
var LookPath = exec.LookPath

func findTool(want string) string {
	for _, t := range LocalTools {
		if want != "" && t.Name != want {
			continue
		}
		if _, err := LookPath(t.Name); err == nil {
			return t.Name
		}
	}
	return ""
}

// Message is one chat message.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Reply is a model answer.
type Reply struct {
	Text         string
	InputTokens  int
	OutputTokens int
}

// HTTPClient is swappable in tests.
var HTTPClient = outbound.Client("ai", 5*time.Minute)

// Chat sends messages and returns the answer.
func (e Engine) Chat(ctx context.Context, msgs []Message, maxTokens int) (Reply, error) {
	switch e.Kind {
	case "api":
		return e.chatAPI(ctx, msgs, maxTokens)
	case "tool":
		return e.chatTool(ctx, msgs)
	}
	return Reply{}, ErrNoEngine
}

func (e Engine) chatAPI(ctx context.Context, msgs []Message, maxTokens int) (Reply, error) {
	if maxTokens <= 0 {
		maxTokens = 4096
	}
	body, _ := json.Marshal(map[string]any{
		"model": e.Model, "messages": msgs, "temperature": 0.2, "max_tokens": maxTokens,
	})
	url := strings.TrimRight(e.BaseURL, "/") + "/chat/completions"
	var lastErr error
	for attempt := 0; attempt < 4; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return Reply{}, ctx.Err()
			case <-time.After(time.Duration(2<<attempt) * time.Second):
			}
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
		if err != nil {
			return Reply{}, err
		}
		req.Header.Set("Content-Type", "application/json")
		if e.APIKey != "" {
			req.Header.Set("Authorization", "Bearer "+e.APIKey)
		}
		if e.Provider.Name == "openrouter" {
			req.Header.Set("HTTP-Referer", "https://github.com/Rajarshi44/touchgrass")
			req.Header.Set("X-Title", "touchgrass")
		}
		resp, err := HTTPClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
		resp.Body.Close()
		if resp.StatusCode == 429 || resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("%s: HTTP %d: %s", e.Provider.Label, resp.StatusCode, short(data))
			continue
		}
		if resp.StatusCode >= 400 {
			return Reply{}, fmt.Errorf("%s: HTTP %d: %s", e.Provider.Label, resp.StatusCode, short(data))
		}
		var out struct {
			Choices []struct {
				Message struct {
					Content any `json:"content"`
				} `json:"message"`
			} `json:"choices"`
			Usage struct {
				In  int `json:"prompt_tokens"`
				Out int `json:"completion_tokens"`
			} `json:"usage"`
		}
		if err := json.Unmarshal(data, &out); err != nil {
			return Reply{}, fmt.Errorf("%s: unreadable reply: %w", e.Provider.Label, err)
		}
		if len(out.Choices) == 0 {
			return Reply{}, fmt.Errorf("%s: empty reply", e.Provider.Label)
		}
		return Reply{Text: contentText(out.Choices[0].Message.Content), InputTokens: out.Usage.In, OutputTokens: out.Usage.Out}, nil
	}
	return Reply{}, lastErr
}

// contentText accepts a plain string or a list of content parts.
func contentText(c any) string {
	switch v := c.(type) {
	case string:
		return v
	case []any:
		var b strings.Builder
		for _, p := range v {
			if m, ok := p.(map[string]any); ok {
				if t, ok := m["text"].(string); ok {
					b.WriteString(t)
				}
			}
		}
		return b.String()
	}
	return ""
}

func short(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 300 {
		s = s[:300] + "…"
	}
	return s
}

func (e Engine) chatTool(ctx context.Context, msgs []Message) (Reply, error) {
	var prompt strings.Builder
	for _, m := range msgs {
		prompt.WriteString(m.Content + "\n\n")
	}
	var args []string
	for _, t := range LocalTools {
		if t.Name == e.Tool {
			args = append(args, t.Args...)
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, e.Tool, args...)
	cmd.Stdin = strings.NewReader(prompt.String())
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	cmd.Dir = os.TempDir() // never let the tool roam the user's project
	if err := cmd.Run(); err != nil {
		if strings.Contains(strings.ToLower(errb.String()), "unknown option") {
			return Reply{}, fmt.Errorf("the %s on this computer is too old: touchgrass starts it without any tools, so that a job posting can't make it do things, and this version can't do that. Update it (for Claude Code: claude update)", e.Tool)
		}
		return Reply{}, fmt.Errorf("%s failed: %v: %s", e.Tool, err, short(errb.Bytes()))
	}
	text := strings.TrimSpace(out.String())
	if text == "" {
		return Reply{}, fmt.Errorf("%s returned nothing: %s", e.Tool, short(errb.Bytes()))
	}
	// The tool sends the prompt on to its own service; say so in the outbound log.
	outbound.Record(outbound.Entry{Purpose: "ai", Method: "CLI", Host: e.Tool, Path: "the AI tool on this computer, which sends it to its own service",
		Sent: int64(prompt.Len()), Received: int64(len(text))})
	return Reply{Text: text}, nil
}

// ExtractJSON finds the first complete JSON object in a model answer (models sometimes add
// prose or code fences around it).
func ExtractJSON(s string) (string, error) {
	start := strings.IndexByte(s, '{')
	for start >= 0 {
		depth, inStr, esc := 0, false, false
		for i := start; i < len(s); i++ {
			c := s[i]
			if inStr {
				switch {
				case esc:
					esc = false
				case c == '\\':
					esc = true
				case c == '"':
					inStr = false
				}
				continue
			}
			switch c {
			case '"':
				inStr = true
			case '{':
				depth++
			case '}':
				depth--
				if depth == 0 {
					cand := s[start : i+1]
					if json.Valid([]byte(cand)) {
						return cand, nil
					}
					i = len(s)
				}
			}
		}
		next := strings.IndexByte(s[start+1:], '{')
		if next < 0 {
			break
		}
		start += next + 1
	}
	return "", errors.New("the AI answer had no JSON object")
}
