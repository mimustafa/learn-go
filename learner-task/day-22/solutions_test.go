package day22

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

var errTemporary = errors.New("temporary")

type job struct{ id string }

type idempotentProcessor struct {
	mu        sync.Mutex
	completed map[string]bool
	attempts  map[string]int
	effects   int
}

func (p *idempotentProcessor) run(ctx context.Context, j job) error {
	p.mu.Lock()
	if p.completed[j.id] {
		p.mu.Unlock()
		return nil
	}
	p.attempts[j.id]++
	attempt := p.attempts[j.id]
	p.mu.Unlock()
	if attempt == 1 {
		// Simulate a transient failure so the retry path is exercised.
		return errTemporary
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(time.Millisecond):
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	// Recheck under the lock so concurrent replays cannot apply the effect twice.
	if !p.completed[j.id] {
		p.completed[j.id] = true
		p.effects++
	}
	return nil
}

func retryJob(ctx context.Context, p *idempotentProcessor, j job) error {
	// Bound attempts and make the backoff interruptible by cancellation.
	for attempt := 0; attempt < 3; attempt++ {
		err := p.run(ctx, j)
		if err == nil || !errors.Is(err, errTemporary) {
			return err
		}
		timer := time.NewTimer(time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return errTemporary
}

func TestBoundedWorkersRetryReplayAndDrain(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	p := &idempotentProcessor{completed: make(map[string]bool), attempts: make(map[string]int)}
	jobs := make(chan job, 4)
	for i := 0; i < 4; i++ {
		jobs <- job{id: string(rune('a' + i))}
	}
	close(jobs)

	var workers sync.WaitGroup
	var stateMu sync.Mutex
	active, maxActive := 0, 0
	for i := 0; i < 2; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for j := range jobs {
				stateMu.Lock()
				active++
				if active > maxActive {
					maxActive = active
				}
				stateMu.Unlock()
				if err := retryJob(ctx, p, j); err != nil {
					t.Errorf("job %s: %v", j.id, err)
				}
				stateMu.Lock()
				active--
				stateMu.Unlock()
			}
		}()
	}
	workers.Wait()
	if err := retryJob(ctx, p, job{id: "a"}); err != nil {
		t.Fatal(err)
	}
	if p.effects != 4 {
		t.Fatalf("effects = %d, want 4 after replay", p.effects)
	}
	if maxActive > 2 {
		t.Fatalf("maximum active workers = %d, want <= 2", maxActive)
	}
}

func TestRetryStopsWhenCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	p := &idempotentProcessor{completed: make(map[string]bool), attempts: make(map[string]int)}
	if err := retryJob(ctx, p, job{id: "cancelled"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}
