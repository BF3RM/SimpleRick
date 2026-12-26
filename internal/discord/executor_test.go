package discord

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Discord answers the first message with a rate limit. It has to be sent again, and the ones after it still have to
// arrive, in order.
func TestRateLimitedMessageIsSentAgain(t *testing.T) {
	received := make(chan string, 10)
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		var payload WebhookPayload
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Error(err)
			return
		}
		received <- payload.Embeds[0].Description
		_ = json.NewEncoder(w).Encode(Message{ID: "1"})
	}))
	defer server.Close()

	executor := ProvideExecutor()
	go func() {
		for _, text := range []string{"first", "second", "third"} {
			executor.EnqueueEmbed(server.URL, Embed{Description: text})
		}
	}()

	for _, want := range []string{"first", "second", "third"} {
		select {
		case got := <-received:
			if got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%q never arrived, the queue is stuck", want)
		}
	}
}

func TestRateLimitWait(t *testing.T) {
	now := time.Unix(1000, 0)
	for _, test := range []struct {
		name, header, value string
		want                time.Duration
		fails               bool
	}{
		{"seconds to wait", "Retry-After", "3", 3 * time.Second, false},
		{"parts of a second", "Retry-After", "0.5", 500 * time.Millisecond, false},
		{"only the time of the reset", "X-RateLimit-Reset", "1002.5", 2500 * time.Millisecond, false},
		{"the reset has passed", "X-RateLimit-Reset", "990", 0, false},
		{"no header", "X-Other", "1", 0, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			res := &http.Response{Header: http.Header{}}
			res.Header.Set(test.header, test.value)
			got, err := getRateLimitWait(res, now)
			if (err != nil) != test.fails || got != test.want {
				t.Fatalf("got %s, %v", got, err)
			}
		})
	}
}
