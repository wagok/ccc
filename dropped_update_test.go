package main

import (
	"encoding/json"
	"testing"
)

// Every raw update below was taken from ~/.ccc/dropped-updates.jsonl, where
// creating an agent's topic logged a drop and warned the human, in that very
// topic, that their (nonexistent) message had not been delivered.
func TestTelegramServiceField(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{
			name: "topic creation notice is a service message",
			raw: `{"message":{"chat":{"id":-1003570561365,"is_forum":true},"date":1,"from":{"id":7},
			       "forum_topic_created":{"name":"msi:army","icon_color":7322096},
			       "is_topic_message":true,"message_id":9,"message_thread_id":26779}}`,
			want: "forum_topic_created",
		},
		{
			name: "topic closed is a service message too",
			raw: `{"message":{"chat":{"id":-1003570561365},"date":1,
			       "forum_topic_closed":{},"message_id":9,"message_thread_id":21636}}`,
			want: "forum_topic_closed",
		},
		{
			// The case the warning exists for: a real message CCC cannot read.
			// It must keep reaching the human.
			name: "a sticker carries no text and is not a service message",
			raw: `{"message":{"chat":{"id":-100},"date":1,"message_id":9,
			       "message_thread_id":59,"sticker":{"file_id":"abc"}}}`,
			want: "",
		},
		{
			name: "ordinary text message",
			raw:  `{"message":{"chat":{"id":-100},"date":1,"message_id":9,"text":"привет"}}`,
			want: "",
		},
		{
			name: "update without a message at all",
			raw:  `{"callback_query":{"id":"1","data":"x"}}`,
			want: "",
		},
		{
			name: "malformed update is not a service message",
			raw:  `not json`,
			want: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := telegramServiceField(json.RawMessage(tc.raw)); got != tc.want {
				t.Fatalf("telegramServiceField = %q, want %q", got, tc.want)
			}
		})
	}

	if got := telegramServiceField(nil); got != "" {
		t.Fatalf("empty update = %q, want \"\"", got)
	}
}
