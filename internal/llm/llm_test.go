package llm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseKeyLine(t *testing.T) {
	cases := []struct {
		line, name, val string
		ok              bool
	}{
		{"OPENAI_API_KEY=sk-1", "OPENAI_API_KEY", "sk-1", true},
		{"export GROQ_API_KEY=\"gsk 2\"", "GROQ_API_KEY", "gsk 2", true},
		{"X='a#b'", "X", "a#b", true},
		{"X=abc # comment", "X", "abc", true},
		{"# OPENAI_API_KEY=nope", "", "", false},
		{"", "", "", false},
		{"novalue", "", "", false},
	}
	for _, c := range cases {
		n, v, ok := ParseKeyLine(c.line)
		if n != c.name || v != c.val || ok != c.ok {
			t.Errorf("ParseKeyLine(%q) = %q %q %v", c.line, n, v, ok)
		}
	}
}

func TestLoadKeysPrecedence(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.env"), filepath.Join(dir, "b.env")
	os.WriteFile(a, []byte("GEMINI_API_KEY=first\n"), 0o600)
	os.WriteFile(b, []byte("GEMINI_API_KEY=second\nGROQ_API_KEY=g\n"), 0o600)
	k := LoadKeys(a, b)
	if k["GEMINI_API_KEY"] != "first" || k["GROQ_API_KEY"] != "g" {
		t.Fatalf("got %v", k)
	}
	t.Setenv("GEMINI_API_KEY", "env")
	if k.Get("GEMINI_API_KEY") != "env" {
		t.Fatal("environment should win over the keys file")
	}
}

func noTools(t *testing.T) {
	old := LookPath
	LookPath = func(string) (string, error) { return "", errors.New("none") }
	t.Cleanup(func() { LookPath = old })
	for _, p := range Providers {
		if p.KeyEnv != "" {
			t.Setenv(p.KeyEnv, "")
		}
	}
	t.Setenv("AI_PROVIDER", "")
	t.Setenv("AI_MODEL", "")
	t.Setenv("AI_TOOL", "")
}

func TestResolve(t *testing.T) {
	noTools(t)
	if _, err := Resolve("auto", "", "", Keys{}); !errors.Is(err, ErrNoEngine) {
		t.Fatalf("no key, no tool: want ErrNoEngine, got %v", err)
	}
	e, err := Resolve("auto", "", "", Keys{"GROQ_API_KEY": "g"})
	if err != nil || e.Provider.Name != "groq" || e.Model == "" || e.APIKey != "g" {
		t.Fatalf("auto with groq key: %+v %v", e, err)
	}
	if _, err := Resolve("custom", "", "", Keys{}); err == nil {
		t.Fatal("custom without base URL must fail")
	}
	e, err = Resolve("custom", "m1", "", Keys{"AI_BASE_URL": "http://x/v1"})
	if err != nil || e.BaseURL != "http://x/v1" || e.Model != "m1" {
		t.Fatalf("custom: %+v %v", e, err)
	}
	if _, err := Resolve("anthropic", "", "", Keys{}); err == nil {
		t.Fatal("anthropic without key must fail")
	}
	e, err = Resolve("ollama", "", "", Keys{})
	if err != nil || e.BaseURL != "http://localhost:11434/v1" {
		t.Fatalf("ollama: %+v %v", e, err)
	}
	LookPath = func(n string) (string, error) {
		if n == "codex" {
			return "/bin/codex", nil
		}
		return "", errors.New("no")
	}
	e, err = Resolve("auto", "", "", Keys{})
	if err != nil || e.Kind != "tool" || e.Tool != "codex" {
		t.Fatalf("auto should fall back to an installed tool: %+v %v", e, err)
	}
}

func TestChatAPI(t *testing.T) {
	var gotAuth string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		json.NewDecoder(r.Body).Decode(&gotBody)
		w.Write([]byte(`{"choices":[{"message":{"content":"hello"}}],"usage":{"prompt_tokens":12,"completion_tokens":3}}`))
	}))
	defer srv.Close()
	e := Engine{Kind: "api", Provider: Provider{Label: "Test"}, BaseURL: srv.URL + "/v1", APIKey: "k", Model: "m"}
	r, err := e.Chat(context.Background(), []Message{{Role: "user", Content: "hi"}}, 100)
	if err != nil {
		t.Fatal(err)
	}
	if r.Text != "hello" || r.InputTokens != 12 || r.OutputTokens != 3 {
		t.Fatalf("reply %+v", r)
	}
	if gotAuth != "Bearer k" || gotBody["model"] != "m" {
		t.Fatalf("request auth=%q body=%v", gotAuth, gotBody)
	}
}

func TestChatAPIErrorIsReadable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		w.Write([]byte(`{"error":"bad key"}`))
	}))
	defer srv.Close()
	e := Engine{Kind: "api", Provider: Provider{Label: "Test"}, BaseURL: srv.URL, Model: "m"}
	_, err := e.Chat(context.Background(), []Message{{Role: "user", Content: "hi"}}, 10)
	if err == nil || !strings.Contains(err.Error(), "401") || !strings.Contains(err.Error(), "bad key") {
		t.Fatalf("got %v", err)
	}
}

func TestExtractJSON(t *testing.T) {
	cases := map[string]string{
		"```json\n{\"a\": 1}\n```":                  `{"a": 1}`,
		"Sure! {\"a\": \"}\"} and more":             `{"a": "}"}`,
		"noise {not json} then {\"b\": {\"c\": 2}}": `{"b": {"c": 2}}`,
	}
	for in, want := range cases {
		got, err := ExtractJSON(in)
		if err != nil || got != want {
			t.Errorf("ExtractJSON(%q) = %q, %v", in, got, err)
		}
	}
	if _, err := ExtractJSON("no json here"); err == nil {
		t.Error("want error")
	}
}
