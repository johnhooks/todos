package cli

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"todos/internal/logging"
	"todos/internal/query"
	"todos/internal/store"
)

const (
	mcpInitialize  = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"test","version":"0"}}}`
	mcpInitialized = `{"jsonrpc":"2.0","method":"notifications/initialized"}`
)

// mcpSession runs todos mcp with args and sends it each message, waiting for
// the answer to each request before the next. It then closes the command's
// input and returns every line it wrote, decoded, and its exit code.
func mcpSession(t *testing.T, args []string, messages ...string) ([]map[string]any, int) {
	t.Helper()
	in, send := io.Pipe()
	out := &lockedBuffer{}
	a := &app{stdin: in, stdout: out, stderr: io.Discard, now: time.Now}
	ctx := logging.ContextWithLogger(context.Background(), slog.New(slog.DiscardHandler))
	code := make(chan int, 1)
	go func() { code <- a.run(ctx, append([]string{"mcp"}, args...), "1.2.3") }()

	requests := 0
	for _, m := range messages {
		if _, err := send.Write([]byte(m + "\n")); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(m, `"id":`) {
			continue
		}
		requests++
		waitFor(t, func() bool { return strings.Count(out.String(), "\n") >= requests })
	}
	send.Close()
	var exit int
	select {
	case exit = <-code:
	case <-time.After(5 * time.Second):
		t.Fatal("todos mcp did not exit after its input closed")
	}

	var lines []map[string]any
	for line := range strings.Lines(out.String()) {
		var msg map[string]any
		if err := json.Unmarshal([]byte(line), &msg); err != nil || msg["jsonrpc"] != "2.0" {
			t.Fatalf("standard output holds a line that is not a JSON-RPC message: %q", line)
		}
		lines = append(lines, msg)
	}
	return lines, exit
}

func waitFor(t *testing.T, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatal("todos mcp did not answer")
}

func TestMCPOverStdio(t *testing.T) {
	newDB(t)
	lines, code := mcpSession(t, nil, mcpInitialize, mcpInitialized, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	if code != 0 || len(lines) != 2 {
		t.Fatalf("exit %d with %d lines, want 0 with an answer to each request", code, len(lines))
	}
	init, _ := lines[0]["result"].(map[string]any)
	if instructions, _ := init["instructions"].(string); instructions == "" {
		t.Errorf("initialize = %v, want the instructions", lines[0])
	}
	list, _ := lines[1]["result"].(map[string]any)
	tools, _ := list["tools"].([]any)
	var names []string
	for _, tool := range tools {
		names = append(names, tool.(map[string]any)["name"].(string))
	}
	slices.Sort(names)
	want := []string{"add_comment", "add_label", "add_link", "add_person", "add_todo", "get_todo", "list_labels", "list_people", "list_todos", "remove_label", "remove_link", "update_comment", "update_person", "update_todo"}
	if !slices.Equal(names, want) {
		t.Errorf("tools = %v, want %v", names, want)
	}
}

func TestMCPWritesOverStdio(t *testing.T) {
	addTodo := `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"add_todo","arguments":{"title":"Reply on ABC-123"}}}`
	for _, tt := range []struct {
		name string
		args []string
	}{
		{"Write over stdio", nil},
		{"Command's reason not recorded", []string{"--reason", "batch"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			newDB(t)
			lines, code := mcpSession(t, tt.args, mcpInitialize, mcpInitialized, addTodo)
			if code != 0 || len(lines) != 2 {
				t.Fatalf("exit %d with %d lines, want 0 with an answer to each request", code, len(lines))
			}
			if result, _ := lines[1]["result"].(map[string]any); result == nil || result["isError"] == true {
				t.Fatalf("add_todo answered %v", lines[1])
			}
			withStore(t, func(ctx context.Context, s *store.Store) {
				h, err := s.History(ctx, query.View{})
				if err != nil {
					t.Fatal(err)
				}
				if len(h.Items) != 1 || h.Items[0].Op != "add_issue" || h.Items[0].Via != "mcp" || h.Items[0].Reason != "" {
					t.Errorf("history = %+v, want one add_issue via mcp with no reason", h.Items)
				}
			})
		})
	}
}

func TestMCPStopsOnASignal(t *testing.T) {
	newDB(t)
	in, send := io.Pipe()
	defer send.Close()
	out := &lockedBuffer{}
	a := &app{stdin: in, stdout: out, stderr: io.Discard, now: time.Now}
	ctx := logging.ContextWithLogger(context.Background(), slog.New(slog.DiscardHandler))
	code := make(chan int, 1)
	go func() { code <- a.run(ctx, []string{"mcp"}, "1.2.3") }()

	if _, err := send.Write([]byte(mcpInitialize + "\n")); err != nil {
		t.Fatal(err)
	}
	// The handler is set before the session reads its input, so once
	// initialize is answered the interrupt reaches mcp rather than ending the
	// test.
	waitFor(t, func() bool { return strings.Contains(out.String(), `"serverInfo"`) })
	if err := syscall.Kill(os.Getpid(), syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	select {
	case c := <-code:
		if c != 0 {
			t.Errorf("mcp exited %d after an interrupt, want 0", c)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("mcp did not stop after an interrupt")
	}
}
