package health

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRejectedBrokerAddress(t *testing.T) {
	for _, addr := range []string{"other.invalid:19092", "127.0.0.1:9092", "localhost:19092"} {
		if _, err := dialBroker(t.Context(), "tcp", addr); err == nil || err.Error() != "unexpected broker" {
			t.Errorf("unexpected dial result for %q", addr)
		}
	}
}

func TestMissingSecrets(t *testing.T) {
	t.Chdir(t.TempDir())
	want := []string{"postgres", "redis", "kafka"}
	if got := Core()(t.Context()); !slices.Equal(got, want) {
		t.Fatal(got)
	}
}

func TestBadCredentials(t *testing.T) {
	if os.Getenv("KHOOJ_TEST_SERVICES") != "1" {
		t.Skip("use scripts/verify.ps1 -Integration")
	}
	// Establish a positive baseline before trying isolated incorrect credentials.
	t.Chdir("../..")
	if got := Core()(t.Context()); len(got) != 0 {
		t.Fatalf("services unavailable before test: %v", got)
	}
	t.Chdir(t.TempDir())
	if err := os.Mkdir("secrets", 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"database", "redis", "kafka"} {
		if err := os.WriteFile("secrets/"+name+"_password", []byte(strings.Repeat("0", 64)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if got := Core()(t.Context()); !slices.Equal(got, []string{"postgres", "redis", "kafka"}) {
		t.Fatalf("unexpected failures: %v", got)
	}
}

func TestTimeoutAndRecovery(t *testing.T) {
	var offline atomic.Bool
	offline.Store(true)
	m := &monitor{timeout: 100 * time.Millisecond, checks: []check{
		{"postgres", func(ctx context.Context) error {
			if offline.Load() {
				<-ctx.Done()
				return ctx.Err()
			}
			return nil
		}},
		{"redis", func(context.Context) error {
			if offline.Load() {
				return errors.New("private detail")
			}
			return nil
		}},
		{"kafka", func(context.Context) error { return nil }},
	}}
	if got := m.unavailable(t.Context()); !slices.Equal(got, []string{"postgres", "redis"}) {
		t.Fatal(got)
	}
	offline.Store(false)
	if got := m.unavailable(t.Context()); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestConcurrentChecksShareResult(t *testing.T) {
	var calls atomic.Int32
	m := &monitor{timeout: time.Second, ttl: time.Second, checks: []check{
		{"redis", func(context.Context) error { calls.Add(1); return nil }},
	}}
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if len(m.unavailable(t.Context())) != 0 {
				t.Error("unexpected failure")
			}
		})
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("expected 1 check, got %d", calls.Load())
	}
}
