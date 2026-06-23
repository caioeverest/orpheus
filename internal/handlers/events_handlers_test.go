package handlers

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// sseReader streams lines from an SSE response onto a channel so the test can
// assert ordering with a timeout instead of blocking on a never-ending stream.
type sseReader struct {
	lines chan string
}

func newSSEReader(body *bufio.Reader) *sseReader {
	r := &sseReader{lines: make(chan string, 64)}
	go func() {
		for {
			line, err := body.ReadString('\n')
			if line != "" {
				r.lines <- strings.TrimRight(line, "\n")
			}
			if err != nil {
				close(r.lines)
				return
			}
		}
	}()
	return r
}

func (r *sseReader) waitFor(t *testing.T, predicate func(string) bool, what string) {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case line, ok := <-r.lines:
			if !ok {
				t.Fatalf("stream closed before %s", what)
			}
			if predicate(line) {
				return
			}
		case <-deadline:
			t.Fatalf("timed out waiting for %s", what)
		}
	}
}

func TestEventsStreamSnapshotThenDeltaThenHeartbeat(t *testing.T) {
	old := heartbeatInterval
	heartbeatInterval = 30 * time.Millisecond
	defer func() { heartbeatInterval = old }()

	h := newHarness(t)
	srv := httptest.NewServer(h.engine)
	defer srv.Close()

	id, _, hostToken := h.createSession(t)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		srv.URL+"/sessions/"+itoa(id)+"/events", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+hostToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("open stream: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("stream status %d, want 200", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("content-type %q, want text/event-stream", ct)
	}

	reader := newSSEReader(bufio.NewReader(resp.Body))

	// 1. Snapshot arrives on connect (subscription is now active server-side).
	reader.waitFor(t, func(l string) bool { return l == "event: snapshot" }, "snapshot event")

	// 2. A queue mutation from another request fans out as a delta.
	rec := h.do(t, http.MethodPost, "/sessions/"+itoa(id)+"/queue", reqOpts{
		bearer: hostToken,
		body:   addQueueRequest{VideoID: "vid", Title: "t", SingerName: "Host"},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("append: status %d body %s", rec.Code, rec.Body.String())
	}
	reader.waitFor(t, func(l string) bool { return l == "event: "+"queue.changed" }, "queue.changed delta")

	// 3. An idle connection still gets heartbeats under the Heroku cutoff.
	reader.waitFor(t, func(l string) bool { return strings.HasPrefix(l, ": ping") }, "heartbeat ping")
}
