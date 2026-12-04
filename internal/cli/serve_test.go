package cli

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"todos/internal/logging"
)

// lockedBuffer lets a test read what a running command has printed so far.
type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

func TestServeRefusesABadAddress(t *testing.T) {
	for _, addr := range []string{"0.0.0.0:8090", ":8090", "192.168.1.4:8090", "example.com:8090", "nonsense", "127.0.0.1:99999"} {
		dir := filepath.Join(t.TempDir(), "absent")
		t.Setenv("TODOS_DB", filepath.Join(dir, "todos.db"))
		r := run(t, "serve", "--addr", addr)
		if r.code != 2 || !strings.Contains(r.stderr, "--addr") {
			t.Errorf("serve --addr %s: exit %d, stderr %q; want 2 naming --addr", addr, r.code, r.stderr)
		}
		if _, err := os.Stat(dir); err == nil {
			t.Errorf("serve --addr %s opened a database", addr)
		}
	}
}

func TestServeDefaultAddress(t *testing.T) {
	a := &app{stdout: io.Discard, stderr: io.Discard}
	flag := a.serveCmd().Flags().Lookup("addr")
	if flag == nil || flag.DefValue != "127.0.0.1:8090" {
		t.Errorf("--addr default = %v, want 127.0.0.1:8090", flag)
	}
	for _, ok := range []string{"127.0.0.1:8090", "localhost:8090", "[::1]:8090", "127.0.0.2:1"} {
		if !localAddr(ok) {
			t.Errorf("localAddr(%q) = false", ok)
		}
	}
}

func TestServeAddressInUse(t *testing.T) {
	newDB(t)
	held, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	r := run(t, "serve", "--addr", held.Addr().String(), "--json")
	if r.code != 1 || !strings.Contains(r.stderr, `"code":"address_in_use"`) || !strings.Contains(r.stderr, held.Addr().String()) {
		t.Errorf("exit %d, stderr %q; want 1, address_in_use and the address", r.code, r.stderr)
	}
}

// TestServeCannotListen checks that a failure to listen other than an
// address in use is unexpected, with its cause logged.
func TestServeCannotListen(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("only macOS leaves 127.0.0.2 unassigned; elsewhere all of 127/8 answers")
	}
	newDB(t)
	var log lockedBuffer
	ctx := logging.ContextWithLogger(context.Background(), logging.New(&log, slog.LevelInfo))
	r := runWith(t, ctx, "", time.Now, "serve", "--addr", "127.0.0.2:0")
	if r.code != 1 || strings.Contains(r.stderr, "something else is using it") || !strings.Contains(log.String(), "can't assign requested address") {
		t.Errorf("exit %d, stderr %q, log %q", r.code, r.stderr, log.String())
	}
}

// TestServeStopsOnASignal serves on a free port, answers a request, then
// takes an interrupt and exits 0 after closing the database.
func TestServeStopsOnASignal(t *testing.T) {
	newDB(t)
	out := &lockedBuffer{}
	a := &app{stdin: strings.NewReader(""), stdout: out, stderr: io.Discard, now: time.Now}
	ctx := logging.ContextWithLogger(context.Background(), slog.New(slog.DiscardHandler))
	code := make(chan int, 1)
	go func() { code <- a.run(ctx, []string{"serve", "--addr", "127.0.0.1:0"}, "1.2.3") }()

	var base string
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if _, after, ok := strings.Cut(out.String(), "Serving the API on "); ok {
			base, _, _ = strings.Cut(after, " ")
			break
		}
	}
	if base == "" {
		t.Fatal("serve never said where it listens")
	}
	resp, err := http.Get(base + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("health = %d", resp.StatusCode)
	}
	resp, err = http.Get(base + "/today")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("today = %d", resp.StatusCode)
	}
	// A page's write sits behind the same protection as the API's: refused
	// before the page runs, so even an id with no issue answers 403, not 404.
	cross, err := http.NewRequest("POST", base+"/issues/1/pick", nil)
	if err != nil {
		t.Fatal(err)
	}
	cross.Header.Set("Sec-Fetch-Site", "cross-site")
	resp, err = http.DefaultClient.Do(cross)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-site pick = %d, want 403", resp.StatusCode)
	}
	initialize := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"test","version":"0"}}}`
	req, err := http.NewRequest("POST", base+"/mcp", strings.NewReader(initialize))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `"serverInfo":{"name":"todos","version":"1.2.3"}`) {
		t.Fatalf("initialize on /mcp = %d %s", resp.StatusCode, body)
	}

	// The handler is set before serve prints its address, so the interrupt
	// reaches serve rather than ending the test.
	if err := syscall.Kill(os.Getpid(), syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	select {
	case c := <-code:
		if c != 0 {
			t.Errorf("serve exited %d after an interrupt, want 0", c)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("serve did not stop after an interrupt")
	}
	if a.close == nil {
		t.Error("serve opened no database to close")
	}
}
