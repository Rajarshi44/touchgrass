// Package browser drives a Chrome-family browser over the DevTools protocol.
//
// touchgrass keeps its own browser profile (cookies, sign-ins) apart from the
// user's everyday one. Sites the user signs into there stay signed in for
// later applications. The user always types their own passwords: this
// package never reads or fills them.
package browser

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/net/websocket"
)

// Browser is a running browser with a DevTools port.
type Browser struct {
	Port    string
	Visible bool
	Profile string
	cmd     *exec.Cmd
	done    chan struct{}
}

// Options for Launch.
type Options struct {
	Exe     string // browser binary
	Profile string // user data dir; kept between runs
	Visible bool   // a normal window the user can see and use; otherwise headless
}

// Launch starts the browser, or attaches to one already running on the same profile.
func Launch(ctx context.Context, o Options) (*Browser, error) {
	if o.Exe == "" {
		return nil, errors.New("no Chrome, Edge, Brave or Chromium found: install one, or set TOUCHGRASS_BROWSER")
	}
	if err := os.MkdirAll(o.Profile, 0o700); err != nil {
		return nil, err
	}
	if b := attach(o.Profile); b != nil {
		return b, nil
	}
	portFile := filepath.Join(o.Profile, "DevToolsActivePort")
	os.Remove(portFile)
	args := []string{"--remote-debugging-port=0", "--remote-allow-origins=http://127.0.0.1",
		"--user-data-dir=" + o.Profile, "--no-first-run", "--no-default-browser-check", "--disable-sync",
		"--disable-features=Translate,AutofillServerCommunication", "--password-store=basic"}
	if !o.Visible {
		args = append(args, "--headless=new", "--window-size=1280,1800")
	} else {
		args = append(args, "--window-size=1280,1000")
	}
	args = append(args, "about:blank")
	cmd := exec.Command(o.Exe, args...)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("starting the browser: %w", err)
	}
	b := &Browser{Visible: o.Visible, Profile: o.Profile, cmd: cmd, done: make(chan struct{})}
	go func() { cmd.Wait(); close(b.done) }()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		if port, ok := readPort(portFile); ok && alive(port) {
			b.Port = port
			return b, nil
		}
		select {
		case <-b.done:
			return nil, errors.New("the browser closed at start: is another window using touchgrass's browser profile? Close it and try again")
		case <-ctx.Done():
			b.Close()
			return nil, ctx.Err()
		case <-time.After(150 * time.Millisecond):
		}
	}
	b.Close()
	return nil, errors.New("the browser did not start in time; close heavy programs and try again")
}

func attach(profile string) *Browser {
	if port, ok := readPort(filepath.Join(profile, "DevToolsActivePort")); ok && alive(port) {
		return &Browser{Port: port, Profile: profile, Visible: true}
	}
	return nil
}

func readPort(file string) (string, bool) {
	b, err := os.ReadFile(file)
	if err != nil {
		return "", false
	}
	port, _, _ := strings.Cut(strings.TrimSpace(string(b)), "\n")
	port = strings.TrimSpace(port)
	return port, port != ""
}

func alive(port string) bool {
	c := http.Client{Timeout: time.Second}
	r, err := c.Get("http://127.0.0.1:" + port + "/json/version")
	if err != nil {
		return false
	}
	r.Body.Close()
	return r.StatusCode == 200
}

// Alive says whether the browser is still running.
func (b *Browser) Alive() bool { return b != nil && alive(b.Port) }

// Close ends the browser if touchgrass started it.
func (b *Browser) Close() {
	if b == nil {
		return
	}
	if b.cmd != nil && b.cmd.Process != nil {
		b.cmd.Process.Kill()
		select {
		case <-b.done:
		case <-time.After(5 * time.Second):
		}
	}
}

type target struct {
	ID  string `json:"id"`
	URL string `json:"url"`
	WS  string `json:"webSocketDebuggerUrl"`
}

// NewTab opens a tab and connects to it.
func (b *Browser) NewTab(ctx context.Context) (*Tab, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodPut, "http://127.0.0.1:"+b.Port+"/json/new?about:blank", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var t target
	if err := json.NewDecoder(resp.Body).Decode(&t); err != nil || t.WS == "" {
		return nil, fmt.Errorf("opening a tab: %v", err)
	}
	cfg, err := websocket.NewConfig(t.WS, "http://127.0.0.1")
	if err != nil {
		return nil, err
	}
	ws, err := cfg.DialContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("connecting to the tab: %w", err)
	}
	ws.MaxPayloadBytes = 64 << 20
	tab := &Tab{b: b, id: t.ID, ws: ws, pending: map[int64]chan reply{}, events: make(chan event, 64), closed: make(chan struct{})}
	go tab.read()
	for _, m := range []string{"Page.enable", "Runtime.enable"} {
		if _, err := tab.Call(ctx, m, nil); err != nil {
			tab.Close()
			return nil, err
		}
	}
	return tab, nil
}

// Tab is one page.
type Tab struct {
	b       *Browser
	id      string
	ws      *websocket.Conn
	seq     atomic.Int64
	mu      sync.Mutex
	pending map[int64]chan reply
	events  chan event
	closed  chan struct{}
	once    sync.Once
	shown   atomic.Bool // the user has this window in front of them and answers its message boxes
	said    []string    // what the page's message boxes said, until Said is called
}

type reply struct {
	Result json.RawMessage
	Err    error
}

type event struct {
	Method string
	Params json.RawMessage
}

func (t *Tab) read() {
	defer t.once.Do(func() { close(t.closed) })
	for {
		var raw []byte
		if err := websocket.Message.Receive(t.ws, &raw); err != nil {
			t.mu.Lock()
			for id, ch := range t.pending {
				ch <- reply{Err: errors.New("the browser tab closed")}
				delete(t.pending, id)
			}
			t.mu.Unlock()
			return
		}
		var m struct {
			ID     int64           `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
			Result json.RawMessage `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(raw, &m) != nil {
			continue
		}
		if m.Method == "Page.javascriptDialogOpening" && !t.shown.Load() {
			go t.answerBox(m.Params)
		}
		if m.ID == 0 {
			select {
			case t.events <- event{m.Method, m.Params}:
			default: // nobody waiting; drop
			}
			continue
		}
		t.mu.Lock()
		ch := t.pending[m.ID]
		delete(t.pending, m.ID)
		t.mu.Unlock()
		if ch == nil {
			continue
		}
		if m.Error != nil {
			ch <- reply{Err: errors.New(m.Error.Message)}
		} else {
			ch <- reply{Result: m.Result}
		}
	}
}

// A box that only asks whether to go on with what was just pressed. "You applied before, apply
// again?" is a decision, and so is anything that throws something away.
var (
	goOn   = regexp.MustCompile(`(?i)\b(submit|send|upload|continue|proceed)\b|absenden|hochladen|fortfahren|envoyer|continuer|enviar|continuar|inviare|continuare|versturen|doorgaan|送信|応募`)
	decide = regexp.MustCompile(`(?i)already|again|duplicate|delete|remove|discard|lose|lost|leave|cancel|without|bereits|erneut|l[öo]schen|verwerfen|ohne|d[ée]j[àa]|sans|supprimer|\bya\b|sin|eliminar|gi[àa]|senza|\bal\b|zonder|すでに|既に|削除`)
)

// answerBox closes a message box of the page. While one is open the page stands still, and so
// would touchgrass.
func (t *Tab) answerBox(raw json.RawMessage) {
	var d struct{ Type, Message string }
	json.Unmarshal(raw, &d)
	yes := d.Type == "alert" || d.Type == "beforeunload" || d.Type == "confirm" && goOn.MatchString(d.Message) && !decide.MatchString(d.Message)
	if msg := strings.TrimSpace(d.Message); msg != "" && d.Type != "beforeunload" {
		t.mu.Lock()
		t.said = append(t.said, msg)
		t.mu.Unlock()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	t.Call(ctx, "Page.handleJavaScriptDialog", map[string]any{"accept": yes})
}

// Said gives what the page's message boxes said since Hush was last called.
func (t *Tab) Said() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]string(nil), t.said...)
}

// Hush forgets what the message boxes said: something new is about to happen.
func (t *Tab) Hush() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.said = nil
}

// Call sends one DevTools command.
func (t *Tab) Call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	id := t.seq.Add(1)
	ch := make(chan reply, 1)
	t.mu.Lock()
	t.pending[id] = ch
	t.mu.Unlock()
	msg, _ := json.Marshal(map[string]any{"id": id, "method": method, "params": params})
	if err := websocket.Message.Send(t.ws, string(msg)); err != nil {
		return nil, err
	}
	select {
	case r := <-ch:
		return r.Result, r.Err
	case <-t.closed:
		return nil, errors.New("the browser tab closed")
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Closed is closed when the tab goes away (for example, the user closed it).
func (t *Tab) Closed() <-chan struct{} { return t.closed }

// Navigate loads a URL and waits for the page to finish loading.
func (t *Tab) Navigate(ctx context.Context, url string) error {
	t.Hush()
	t.drain()
	res, err := t.Call(ctx, "Page.navigate", map[string]any{"url": url})
	if err != nil {
		return err
	}
	var r struct {
		ErrorText string `json:"errorText"`
	}
	json.Unmarshal(res, &r)
	if r.ErrorText != "" {
		return fmt.Errorf("could not open %s: %s", url, r.ErrorText)
	}
	// The blank start page can report its own load late: wait until we have really left it.
	for i := 0; i < 120; i++ {
		var href string
		if err := t.Eval(ctx, `location.href`, &href); err == nil && href != "about:blank" {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	return t.WaitLoad(ctx, 8*time.Second) // a stuck advert or tracker must not hold up the form
}

func (t *Tab) drain() {
	for {
		select {
		case <-t.events:
		default:
			return
		}
	}
}

// WaitLoad waits for the next page load (or the timeout), then a moment for scripts to render.
func (t *Tab) WaitLoad(ctx context.Context, timeout time.Duration) error {
	tm := time.NewTimer(timeout)
	defer tm.Stop()
	for {
		select {
		case e := <-t.events:
			if e.Method == "Page.loadEventFired" {
				return t.Settle(ctx)
			}
		case <-tm.C:
			return t.Settle(ctx)
		case <-t.closed:
			return errors.New("the browser tab closed")
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// Settle waits until the document is complete and the page stops changing for a moment.
func (t *Tab) Settle(ctx context.Context) error {
	var last int
	stable := 0
	for i := 0; i < 40; i++ {
		var n int
		// After two seconds a readable page will do, even if something in it is still loading.
		if err := t.Eval(ctx, fmt.Sprintf(`document.readyState === "complete" || %t && document.readyState === "interactive" ? document.getElementsByTagName("*").length : -1`, i > 8), &n); err != nil {
			return err
		}
		if n > 0 && n == last {
			if stable++; stable >= 2 {
				return nil
			}
		} else {
			stable = 0
		}
		last = n
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}
	return nil
}

// Eval runs JavaScript in the page (promises are awaited) and decodes the result into out.
func (t *Tab) Eval(ctx context.Context, expr string, out any) error {
	res, err := t.Call(ctx, "Runtime.evaluate", map[string]any{"expression": expr, "returnByValue": true, "awaitPromise": true})
	if err != nil {
		return err
	}
	var r struct {
		Result struct {
			Value json.RawMessage `json:"value"`
		} `json:"result"`
		Exception *struct {
			Text      string `json:"text"`
			Exception struct {
				Description string `json:"description"`
			} `json:"exception"`
		} `json:"exceptionDetails"`
	}
	if err := json.Unmarshal(res, &r); err != nil {
		return err
	}
	if r.Exception != nil {
		return fmt.Errorf("page script failed: %s %s", r.Exception.Text, r.Exception.Exception.Description)
	}
	if out == nil || len(r.Result.Value) == 0 {
		return nil
	}
	return json.Unmarshal(r.Result.Value, out)
}

// SetFiles puts local files into the file input matching a CSS selector.
func (t *Tab) SetFiles(ctx context.Context, selector string, files []string) error {
	sel, _ := json.Marshal(selector)
	return t.SetFilesAt(ctx, "document.querySelector("+string(sel)+")", files)
}

// SetFilesAt is SetFiles for a field that a script finds, such as one inside a shadow root.
func (t *Tab) SetFilesAt(ctx context.Context, find string, files []string) error {
	res, err := t.Call(ctx, "Runtime.evaluate", map[string]any{"expression": find})
	if err != nil {
		return err
	}
	var r struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
	}
	json.Unmarshal(res, &r)
	if r.Result.ObjectID == "" {
		return fmt.Errorf("no file field %s on the page", find)
	}
	abs := make([]string, len(files))
	for i, f := range files {
		abs[i], _ = filepath.Abs(f)
	}
	_, err = t.Call(ctx, "DOM.setFileInputFiles", map[string]any{"files": abs, "objectId": r.Result.ObjectID})
	return err
}

// Screenshot returns a PNG of the whole page.
func (t *Tab) Screenshot(ctx context.Context) ([]byte, error) {
	t.Settle(ctx)
	sctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	res, err := t.Call(sctx, "Page.captureScreenshot", map[string]any{"format": "png"})
	if err != nil {
		return nil, err
	}
	var r struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(res, &r); err != nil {
		return nil, err
	}
	return base64.StdEncoding.DecodeString(r.Data)
}

// Front brings the tab's window to the front.
func (t *Tab) Front(ctx context.Context) error {
	t.shown.Store(true)
	_, err := t.Call(ctx, "Page.bringToFront", nil)
	return err
}

// Close closes the tab.
func (t *Tab) Close() {
	t.ws.Close()
	c := http.Client{Timeout: 2 * time.Second}
	if r, err := c.Get("http://127.0.0.1:" + t.b.Port + "/json/close/" + t.id); err == nil {
		r.Body.Close()
	}
}

// Detach drops the connection but leaves the tab open for the user.
func (t *Tab) Detach() { t.ws.Close() }
