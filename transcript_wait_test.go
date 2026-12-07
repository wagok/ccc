package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

const (
	tUser     = `{"type":"user","message":{"role":"user","content":"привет"}}` + "\n"
	tTool     = `{"type":"assistant","requestId":"req1","message":{"role":"assistant","content":[{"type":"tool_use","name":"Bash"}]}}` + "\n"
	tProgress = `{"type":"assistant","requestId":"req1","message":{"role":"assistant","content":[{"type":"text","text":"сейчас посмотрю"}]}}` + "\n"
	tReply    = `{"type":"assistant","requestId":"req9","message":{"role":"assistant","content":[{"type":"text","text":"ответ"}]}}` + "\n"
	// A snapshot of what was sent to the API: it repeats an existing message,
	// role and all, and must never be read as a message of its own.
	tBlob = `{"type":"api-request-blob","message":{"role":"assistant","content":[{"type":"text","text":"ответ"}]}}` + "\n"
)

func writeTranscript(t *testing.T, name, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write transcript: %v", err)
	}
	return path
}

func appendLater(path, line string, after time.Duration) {
	go func() {
		time.Sleep(after)
		f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			return
		}
		defer f.Close()
		f.WriteString(line)
	}()
}

// Claude Code is still writing the turn when the Stop hook fires. Reading at a
// fixed delay either missed the reply entirely or — worse — picked up the
// agent's earlier progress line and sent that to the human as the answer.
// waitForAssistantMessage waits for the writer to go quiet first.
func TestWaitForAssistantMessage(t *testing.T) {
	t.Run("text already flushed", func(t *testing.T) {
		path := writeTranscript(t, "done.jsonl", tUser+tReply)
		if got := waitForAssistantMessage(path); got != "ответ" {
			t.Fatalf("waitForAssistantMessage = %q, want %q", got, "ответ")
		}
	})

	t.Run("text lands after the hook fires", func(t *testing.T) {
		path := writeTranscript(t, "late.jsonl", tUser+tTool)
		appendLater(path, tReply, transcriptQuietFor/2)
		if got := waitForAssistantMessage(path); got != "ответ" {
			t.Fatalf("late text lost: waitForAssistantMessage = %q, want %q", got, "ответ")
		}
	})

	// The turn's whole voice goes to the human: the "looking into it" line the
	// agent wrote early AND the answer it finished with. Reading too soon cut
	// the turn off at the progress line and sent that alone, which reads as the
	// agent having answered when it had not.
	t.Run("progress line and reply both arrive, in order", func(t *testing.T) {
		path := writeTranscript(t, "stale.jsonl", tUser+tProgress+tTool)
		appendLater(path, tReply, transcriptQuietFor/2)
		if got := waitForAssistantMessage(path); got != "сейчас посмотрю\n\nответ" {
			t.Fatalf("turn truncated: got %q", got)
		}
	})

	t.Run("a turn with no text at all stays empty", func(t *testing.T) {
		path := writeTranscript(t, "silent.jsonl", tUser+tTool)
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

func TestGetLastAssistantMessageIgnoresRequestSnapshots(t *testing.T) {
	path := writeTranscript(t, "blob.jsonl", tUser+tReply+tBlob)
	if got := getLastAssistantMessage(path); got != "ответ" {
		t.Fatalf("request snapshot counted as a message: got %q, want %q", got, "ответ")
	}
}

func TestTranscriptMessageRole(t *testing.T) {
	tests := []struct {
		entryType, role, want string
	}{
		{"assistant", "assistant", "assistant"},
		{"user", "user", "user"},
		{"api-request-blob", "assistant", ""},
		{"api-request-blob", "user", ""},
		{"queue-operation", "user", ""},
		{"system", "", ""},
		{"", "assistant", "assistant"}, // older transcripts carried only the role
		{"", "user", "user"},
	}
	for _, tc := range tests {
		if got := transcriptMessageRole(tc.entryType, tc.role); got != tc.want {
			t.Errorf("transcriptMessageRole(%q, %q) = %q, want %q", tc.entryType, tc.role, got, tc.want)
		}
	}
}
