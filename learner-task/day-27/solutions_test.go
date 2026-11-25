package day27

import (
	"context"
	"crypto/subtle"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

type fixedWindow struct {
	mu     sync.Mutex
	start  time.Time
	used   int
	limit  int
	window time.Duration
}

func (l *fixedWindow) allow(now time.Time) bool {
	// The mutex protects both the window start and its shared request count.
	l.mu.Lock()
	defer l.mu.Unlock()
	if now.Sub(l.start) >= l.window {
		l.start, l.used = now, 0
	}
	if l.used >= l.limit {
		return false
	}
	l.used++
	return true
}

func TestLimiterAndFixedLengthToken(t *testing.T) {
	now := time.Now()
	limiter := &fixedWindow{start: now, limit: 2, window: time.Minute}
	if !limiter.allow(now) || !limiter.allow(now) || limiter.allow(now) {
		t.Fatal("limiter did not enforce its configured window")
	}
	want, got := []byte("fixed-length-token"), []byte("fixed-length-token")
	if len(want) != len(got) || subtle.ConstantTimeCompare(want, got) != 1 {
		t.Fatal("matching token rejected")
	}
}

func TestOutboundDeadlineBoundsWait(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	// The request deadline bounds waiting even though the client timeout is longer.
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Timeout: time.Second}
	response, err := client.Do(request)
	if response != nil {
		response.Body.Close()
	}
	if err == nil {
		t.Fatal("expected deadline error")
	}
}
