package main

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestCustomWaitGroup_AddDone(t *testing.T) {
	tests := []struct {
		name   string
		deltas []int
		panic  bool
	}{
		{
			name:   "Add после Done",
			deltas: []int{1, -1},
			panic:  false,
		},
		{
			name:   "panic при негативном счетчике",
			deltas: []int{-1},
			panic:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wg := NewCustomWaitGroup()
			defer func() {
				if r := recover(); r != nil {
					if !tt.panic {
						t.Fatalf("unexpected panic: %v", r)
					}
				} else if tt.panic {
					t.Fatalf("expected panic but didn't happen")
				}
			}()

			for _, delta := range tt.deltas {
				if delta == -1 {
					wg.Done()
				} else {
					wg.Add(delta)
				}
			}
		})
	}
}

func TestCustomWaitGroup_WaitWithoutAdd(t *testing.T) {
	wg := NewCustomWaitGroup()
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Wait blocked when counter is zero")
	}
}

func TestCustomWaitGroup_WaitWithAdd(t *testing.T) {
	wg := NewCustomWaitGroup()
	finished := make(chan struct{})

	wg.Go(func() {
		time.Sleep(50 * time.Millisecond)
	})

	go func() {
		wg.Wait()
		close(finished)
	}()

	select {
	case <-finished:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("Wait didn't unblock after Done")
	}
}

func TestCustomWaitGroup_Go(t *testing.T) {
	wg := NewCustomWaitGroup()
	var called atomic.Bool

	wg.Go(func() {
		called.Store(true)
	})

	wg.Wait()

	if !called.Load() {
		t.Fatal("Go did not run the function")
	}
}
