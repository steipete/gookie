package sweetcookie

import (
	"fmt"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestBlockedLookupFallsBackAtDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		defer close(release)
		start := time.Now()
		calls := 0
		const timeout = 40 * time.Millisecond
		pw, err := gnomeKeyringPassword(timeout,
			func() (string, error) { <-release; return "late", nil },
			func() (string, error) { calls++; return "fallback", nil })
		if err != nil || pw != "fallback" || calls != 1 {
			t.Fatalf("expected one fallback, got %d calls and error %v", calls, err)
		}
		if elapsed := time.Since(start); elapsed != timeout {
			t.Fatalf("blocked for %s, want %s", elapsed, timeout)
		}
	})
}

func TestGnomeKeyringPassword_UsesKeyringWhenItReturns(t *testing.T) {
	pw, err := gnomeKeyringPassword(time.Second,
		func() (string, error) { return "from-keyring", nil },
		func() (string, error) { t.Fatal("secret-tool called"); return "", nil },
	)
	if err != nil {
		t.Fatal(err)
	}
	if pw != "from-keyring" {
		t.Fatal("unexpected lookup result")
	}
}

func TestValueWithin_RejectsBadInput(t *testing.T) {
	if _, err := valueWithin(time.Second, nil); err == nil {
		t.Fatal("nil lookup")
	}
	if _, err := valueWithin(0, func() (string, error) { return "x", nil }); err == nil {
		t.Fatal("zero timeout")
	}
	if _, err := gnomeKeyringPassword(time.Second, func() (string, error) {
		return "", fmt.Errorf("locked")
	}, nil); err == nil {
		t.Fatal("missing secret lookup")
	}
}

func TestOutstandingLookupIsBounded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		defer close(release)
		calls := 0
		lookup := func() (string, error) {
			calls++
			<-release
			return "late", nil
		}
		if _, err := valueWithin(time.Second, lookup); err == nil || !strings.Contains(err.Error(), "timed out") {
			t.Fatalf("expected timeout, got %v", err)
		}
		start := time.Now()
		for range 2 {
			if _, err := valueWithin(time.Minute, lookup); err == nil {
				t.Fatal("blocked lookup unexpectedly completed")
			}
		}
		pw, err := gnomeKeyringPassword(time.Minute, lookup, func() (string, error) { return "fallback", nil })
		synctest.Wait()
		if err != nil || pw != "fallback" || calls != 1 || !time.Now().Equal(start) {
			t.Fatalf("expected immediate fallback, got %d calls, delay %s, err=%v", calls, time.Since(start), err)
		}
	})
}

func TestQueuedLookup(t *testing.T) {
	for _, tc := range []struct {
		name        string
		timeout     time.Duration
		wantTimeout bool
	}{
		{"wait for active lookup", time.Second, false},
		{"respect own timeout", 10 * time.Millisecond, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				done := make(chan struct{})
				defer func() { <-done }()
				go func() {
					defer close(done)
					_, err := valueWithin(time.Second, func() (string, error) {
						time.Sleep(20 * time.Millisecond)
						return "first", nil
					})
					if err != nil {
						t.Errorf("first lookup: %v", err)
					}
				}()
				synctest.Wait()

				called := false
				second := func() (string, error) { called = true; return "second", nil }
				if tc.wantTimeout {
					if _, err := valueWithin(tc.timeout, second); err == nil || called {
						t.Fatalf("queued lookup err=%v called=%v", err, called)
					}
					return
				}
				pw, err := gnomeKeyringPassword(tc.timeout, second, func() (string, error) { return "fallback", nil })
				if err != nil || pw != "second" || !called {
					t.Fatalf("queued lookup did not complete: %v", err)
				}
			})
		})
	}
}
