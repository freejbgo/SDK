package testwait

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestPollUntilSucceeds(t *testing.T) {
	var n atomic.Int32
	done := make(chan struct{})
	go func() {
		time.Sleep(20 * time.Millisecond)
		n.Store(1)
		close(done)
	}()
	PollUntil(t, time.Second, "flag set", func() bool {
		return n.Load() == 1
	})
	<-done
}

func TestWaitChanReceives(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 7
	WaitChan(t, ch, time.Second, "timeout", func(v int) {
		if v != 7 {
			t.Fatalf("got %d", v)
		}
	})
}

func TestWaitElapsedSince(t *testing.T) {
	anchor := time.Now()
	start := time.Now()
	WaitElapsedSince(t, anchor, 25*time.Millisecond, "elapsed")
	if time.Since(start) < 20*time.Millisecond {
		t.Fatalf("returned too early: %v", time.Since(start))
	}
}

func TestWaitSignalOrAfterTimeoutPath(t *testing.T) {
	ch := make(chan struct{})
	called := false
	WaitSignalOrAfter(t, ch, 30*time.Millisecond, func() {
		t.Fatal("unexpected signal")
	}, func() {
		called = true
	})
	if !called {
		t.Fatal("onTimeout not invoked")
	}
}
