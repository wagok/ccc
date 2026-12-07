package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Claude Code flushes the turn's closing text block to the transcript a beat
// after the Stop hook fires. Under load that beat stretched past the hook's
// single read, so the human got a warning where the answer should have been —
// and in live mode the warning overwrote the text they had just watched stream
// in. waitForAssistantMessage is what waits that beat out.
func TestWaitForAssistantMessage(t *testing.T) {
	const userLine = `{"type":"user","message":{"role":"user","content":"привет"}}` + "\n"
	const replyLine = `{"type":"assistant","message":{"role":"assistant","content":[{"type":"text","text":"ответ"}]}}` + "\n"
	const toolLine = `{"type":"assistant","message":{"role":"assistant","content":[{"type":"tool_use","name":"Bash"}]}}` + "\n"

	write := func(t *testing.T, name, body string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatalf("write transcript: %v", err)
		}
		return path
	}

	t.Run("text already flushed", func(t *testing.T) {
		path := write(t, "done.jsonl", userLine+replyLine)
		if got := waitForAssistantMessage(path); got != "ответ" {
			t.Fatalf("waitForAssistantMessage = %q, want %q", got, "ответ")
		}
	})

	t.Run("text lands after the first read", func(t *testing.T) {
		path := write(t, "late.jsonl", userLine+toolLine)
		go func() {
			time.Sleep(transcriptFirstWait + transcriptRetryWait/2)
			f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
			if err != nil {
				return
			}
			defer f.Close()
			f.WriteString(replyLine)
		}()
		if got := waitForAssistantMessage(path); got != "ответ" {
			t.Fatalf("late text lost: waitForAssistantMessage = %q, want %q", got, "ответ")
		}
	})

	t.Run("a turn with no text at all stays empty", func(t *testing.T) {
		path := write(t, "silent.jsonl", userLine+toolLine)
		if got := waitForAssistantMessage(path); got != "" {
			t.Fatalf("waitForAssistantMessage = %q, want empty", got)
		}
	})

	t.Run("missing file is not an error", func(t *testing.T) {
		if got := waitForAssistantMessage(filepath.Join(t.TempDir(), "nope.jsonl")); got != "" {
			t.Fatalf("waitForAssistantMessage = %q, want empty", got)
		}
	})
}
