package main

import (
	"fmt"
	"sync/atomic"
	"time"
)

func main() {
	wg := NewCustomWaitGroup()

	wg.Add(10)
	for i := range 10 {
		go func() {
			defer wg.Done()
			time.Sleep(3 * time.Second)
			fmt.Printf("goroutine %d completed\n", i)
		}()
	}

	wg.Wait()
	fmt.Println("all goroutines are completed")
}

type CustomWaitGroup struct {
	state atomic.Uint64
	sema  chan struct{}
}

func NewCustomWaitGroup() *CustomWaitGroup {
	return &CustomWaitGroup{
		sema: make(chan struct{}),
	}
}

func (w *CustomWaitGroup) Add(delta int) {
	state := w.state.Add(uint64(delta) << 32)
	counter := int32(state >> 32)
	waiters := uint32(state & 0xffffffff)
	if counter < 0 {
		panic("counter is negative")
	}
	if waiters != 0 && delta > 0 && counter == int32(delta) {
		panic("misuse: Add called concurrently with Wait")
	}
	if counter > 0 || waiters == 0 {
		return
	}
	if w.state.Load() != state {
		panic("misuse: Add called concurrently with Wait")
	}
	if counter == 0 && waiters > 0 {
		for range waiters {
			w.sema <- struct{}{}
		}
		w.state.Store(0)
	}
}

func (w *CustomWaitGroup) Done() {
	w.Add(-1)
}

func (w *CustomWaitGroup) Wait() {
	state := w.state.Load()
	counter := int32(state >> 32)
	if counter == 0 {
		w.state.CompareAndSwap(state, 0)
		return
	}
	if w.state.CompareAndSwap(state, state+1) {
		<-w.sema
		return
	}
}

func (w *CustomWaitGroup) Go(f func()) {
	w.Add(1)
	go func() {
		defer func() {
			if x := recover(); x != nil {
				panic(x)
			}

			w.Done()
		}()
		f()
	}()
}
