package main

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// release serves this source as if it were the newest release on GitHub, and counts the downloads.
func release(t *testing.T, badSum bool, hold chan struct{}) (string, *atomic.Int32) {
	t.Helper()
	name := "touchgrass"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	exe := filepath.Join(t.TempDir(), name)
	if out, err := exec.Command("go", "build", "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	prog, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	file := fmt.Sprintf("touchgrass_9.9.9_%s_%s", runtime.GOOS, runtime.GOARCH)
	if runtime.GOOS == "windows" {
		file += ".zip"
		z := zip.NewWriter(&buf)
		w, _ := z.Create(name)
		w.Write(prog)
		z.Close()
	} else {
		file += ".tar.gz"
		g := gzip.NewWriter(&buf)
		a := tar.NewWriter(g)
		a.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(prog))})
		a.Write(prog)
		a.Close()
		g.Close()
	}
	sum := sha256.Sum256(buf.Bytes())
	if badSum {
		sum[0]++
	}
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/checksums.txt" {
			fmt.Fprintf(w, "%x  %s\n", sum, file)
			return
		}
		n.Add(1)
		if hold != nil {
			<-hold
		}
		w.Write(buf.Bytes())
	}))
	t.Cleanup(srv.Close)
	return srv.URL, &n
}

// plugin copies what an AI tool gets from the marketplace, and returns a command that starts it on a
// computer without touchgrass.
func plugin(t *testing.T, url string) func(args ...string) *exec.Cmd {
	t.Helper()
	root, home := filepath.Join(t.TempDir(), "the plugin"), t.TempDir()
	for _, f := range []string{"install.sh", "install.ps1", "bin/touchgrass", "bin/touchgrass.cmd", "bin/install-once.sh", "bin/install-once.ps1"} {
		b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(f)))
		if err != nil {
			t.Fatal(err)
		}
		to := filepath.Join(root, filepath.FromSlash(f))
		os.MkdirAll(filepath.Dir(to), 0o755)
		if err := os.WriteFile(to, b, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	start := filepath.Join(root, "bin", "touchgrass")
	env := []string{"HOME=" + home, "USERPROFILE=" + home, "LOCALAPPDATA=" + filepath.Join(home, "AppData", "Local"),
		"TOUCHGRASS_RELEASE=" + url, "TOUCHGRASS_NO_PATH=1", "TMPDIR=" + home}
	if runtime.GOOS == "windows" {
		start += ".cmd"
		sys := os.Getenv("SystemRoot")
		env = append(env, "SystemRoot="+sys, "TEMP="+home, "TMP="+home, "PATHEXT=.COM;.EXE;.BAT;.CMD",
			"PATH="+sys+`\System32;`+sys+`\System32\WindowsPowerShell\v1.0`)
	} else {
		env = append(env, "PATH="+filepath.Dir(start)+":/usr/bin:/bin:/usr/sbin:/sbin") // Claude Code adds the plugin's bin
	}
	return func(args ...string) *exec.Cmd {
		c := exec.Command(start, args...)
		c.Dir, c.Env = root, env // Codex starts it in the plugin's folder
		return c
	}
}

func TestPluginInstallsTouchgrassByItself(t *testing.T) {
	url, downloads := release(t, false, nil)
	start := plugin(t, url)
	var wg sync.WaitGroup
	for range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := start("mcp")
			var errs bytes.Buffer
			c.Stderr = &errs
			in, _ := c.StdinPipe()
			out, _ := c.StdoutPipe()
			if err := c.Start(); err != nil {
				t.Error(err)
				return
			}
			stop := time.AfterFunc(2*time.Minute, func() { c.Process.Kill() })
			defer stop.Stop()
			fmt.Fprintln(in, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`)
			line, _ := bufio.NewReader(out).ReadString('\n')
			in.Close()
			c.Wait()
			var first struct {
				Result struct {
					ServerInfo struct{ Name string } `json:"serverInfo"`
				}
			}
			if err := json.Unmarshal([]byte(line), &first); err != nil || first.Result.ServerInfo.Name != "touchgrass" {
				t.Errorf("the first line must be the server's answer, got %q (%v)\n%s", line, err, errs.String())
			}
		}()
	}
	wg.Wait()
	if n := downloads.Load(); n != 1 {
		t.Errorf("downloaded %d times, want once", n)
	}
}

// Claude Code waits 30 seconds for a plugin and then stops it. On a slow connection the download has to
// go on, or touchgrass would never arrive.
func TestPluginInstallGoesOnWhenTheAIToolStopsWaiting(t *testing.T) {
	hold := make(chan struct{})
	url, downloads := release(t, false, hold)
	start := plugin(t, url)
	c := start("mcp")
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	until := func(what string, ok func() bool) {
		for end := time.Now().Add(time.Minute); !ok(); time.Sleep(100 * time.Millisecond) {
			if time.Now().After(end) {
				t.Fatal("waited a minute for ", what)
			}
		}
	}
	until("the download", func() bool { return downloads.Load() == 1 })
	if runtime.GOOS == "windows" {
		exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(c.Process.Pid)).Run()
	} else {
		c.Process.Signal(syscall.SIGTERM)
	}
	c.Wait()
	close(hold)

	home := strings.TrimPrefix(c.Env[0], "HOME=")
	until("the install", func() bool {
		if runtime.GOOS == "windows" {
			done, _ := filepath.Glob(filepath.Join(home, "touchgrass-install-*.done"))
			return len(done) > 0
		}
		_, installed := os.Stat(filepath.Join(home, ".local", "bin", "touchgrass"))
		_, busy := os.Lstat(filepath.Join(home, ".local", "bin", ".touchgrass-installing"))
		return installed == nil && busy != nil
	})
	if out, err := start("version").CombinedOutput(); err != nil || downloads.Load() != 1 {
		t.Errorf("the next start must find the program: %v, %d downloads\n%s", err, downloads.Load(), out)
	}
}

func TestPluginRefusesADownloadThatWasChanged(t *testing.T) {
	url, _ := release(t, true, nil)
	out, err := plugin(t, url)("version").CombinedOutput()
	if err == nil || !strings.Contains(string(out), "does not match its published checksum") {
		t.Errorf("want a refusal, got %v\n%s", err, out)
	}
}

// Each AI tool reads its own file. They must stay in step.
func TestPluginFilesAgree(t *testing.T) {
	type manifest struct{ Name, Version, Description string }
	var want manifest
	for i, f := range []string{".claude-plugin/plugin.json", ".codex-plugin/plugin.json"} {
		b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(f)))
		if err != nil {
			t.Fatal(err)
		}
		var m manifest
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(f, err)
		}
		if i == 0 {
			want = m
		} else if m != want {
			t.Errorf("%s says %+v, want %+v", f, m, want)
		}
	}
}
