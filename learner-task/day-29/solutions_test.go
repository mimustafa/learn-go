package day29

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

type outcome struct {
	id      string
	payload string
}

type idempotencyStore struct {
	mu   sync.Mutex
	seen map[string]outcome
	next int
}

func (s *idempotencyStore) create(key, payload string) (outcome, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Replay returns the original result; a different payload under the same key conflicts.
	if prior, ok := s.seen[key]; ok {
		if prior.payload != payload {
			return outcome{}, true, fmt.Errorf("key reused with different payload")
		}
		return prior, true, nil
	}
	s.next++
	result := outcome{id: fmt.Sprintf("obs-%d", s.next), payload: payload}
	s.seen[key] = result
	return result, false, nil
}

func TestIdempotentReplayAfterAmbiguousTimeout(t *testing.T) {
	store := &idempotencyStore{seen: make(map[string]outcome)}
	committed := make(chan struct{})
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		result, duplicate, err := store.create(r.Header.Get("Idempotency-Key"), "TEMP=37")
		if err != nil {
			http.Error(w, "conflict", http.StatusConflict)
			return
		}
		if !duplicate {
			// Simulate a commit whose response arrives after the caller times out.
			close(committed)
			time.Sleep(60 * time.Millisecond)
		}
		fmt.Fprint(w, result.id)
	}))
	defer service.Close()

	client := &http.Client{Timeout: 10 * time.Millisecond}
	request, _ := http.NewRequest(http.MethodPost, service.URL, nil)
	request.Header.Set("Idempotency-Key", "key-1")
	if response, err := client.Do(request); err == nil {
		response.Body.Close()
		t.Fatal("first call should time out after the simulated commit")
	}
	<-committed

	replay, err := http.NewRequestWithContext(context.Background(), http.MethodPost, service.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	replay.Header.Set("Idempotency-Key", "key-1")
	response, err := (&http.Client{Timeout: time.Second}).Do(replay)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("replay status = %d, want 200", response.StatusCode)
	}
	if store.next != 1 {
		t.Fatalf("committed effects = %d, want 1", store.next)
	}
}

func TestIdempotencyKeyPayloadConflict(t *testing.T) {
	store := &idempotencyStore{seen: make(map[string]outcome)}
	_, _, err := store.create("key-1", "TEMP=37")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.create("key-1", "TEMP=38"); err == nil {
		t.Fatal("expected same-key/different-payload conflict")
	}
}
