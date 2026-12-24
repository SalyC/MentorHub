package notification

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestParseStartCode(t *testing.T) {
	tests := []struct {
		name   string
		text   string
		want   string
		wantOK bool
	}{
		{name: "start command", text: "/start abc123", want: "abc123", wantOK: true},
		{name: "trim code whitespace", text: "/start   abc123  ", want: "abc123", wantOK: true},
		{name: "other command", text: "/help", wantOK: false},
		{name: "empty code", text: "/start ", wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseStartCode(tt.text)
			if got != tt.want || ok != tt.wantOK {
				t.Fatalf("parseStartCode(%q) = (%q, %t), want (%q, %t)", tt.text, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestGetUpdatesUsesNextOffsetAndDecodesChatID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.URL.Query().Get("offset"), "42"; got != want {
			t.Errorf("offset = %q, want %q", got, want)
		}
		if got, want := r.URL.Query().Get("timeout"), "30"; got != want {
			t.Errorf("timeout = %q, want %q", got, want)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"result":[{"update_id":42,"message":{"text":"/start code","chat":{"id":9876543210}}}]}`))
	}))
	defer server.Close()

	bot := NewBot("test-token", nil)
	bot.apiBaseURL = server.URL
	bot.httpClient = server.Client()

	updates, err := bot.getUpdates(context.Background(), 41)
	if err != nil {
		t.Fatalf("getUpdates() error = %v", err)
	}
	if len(updates) != 1 {
		t.Fatalf("getUpdates() returned %d updates, want 1", len(updates))
	}
	if updates[0].UpdateID != 42 || updates[0].Message.Chat.ID != 9876543210 {
		t.Fatalf("decoded update = %#v, want update ID 42 and chat ID 9876543210", updates[0])
	}
}
