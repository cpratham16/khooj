// Package health checks the core services without exposing connection details.
package health

import (
	"context"
	"sync"
	"time"
)

type check struct {
	name string
	run  func(context.Context) error
}

type monitor struct {
	checks       []check
	timeout, ttl time.Duration
	mu           sync.Mutex
	expires      time.Time
	failed       []string
}

// Serialize refreshes so concurrent readers share one bounded set of checks.
// A cancelled HTTP request cannot cancel another reader's probes.
func (m *monitor) unavailable(ctx context.Context) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if time.Now().Before(m.expires) || ctx.Err() != nil {
		return m.failed
	}
	deadline, cancel := context.WithTimeout(context.Background(), m.timeout)
	defer cancel()
	results := make(chan int, len(m.checks))
	for i, c := range m.checks {
		go func() {
			if c.run(deadline) != nil {
				results <- -1
				return
			}
			results <- i
		}()
	}
	passed := make([]bool, len(m.checks))
wait:
	for range m.checks {
		select {
		case i := <-results:
			if i >= 0 {
				passed[i] = true
			}
		case <-deadline.Done():
			break wait
		}
	}
	var failed []string
	for i, ok := range passed {
		if !ok {
			failed = append(failed, m.checks[i].name)
		}
	}
	m.failed = failed
	m.expires = time.Now().Add(m.ttl)
	return failed
}
