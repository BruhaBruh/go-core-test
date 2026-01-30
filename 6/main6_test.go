package main

import (
	"context"
	"testing"
	"time"
)

func TestRandomIntGenerator(t *testing.T) {
	t.Run("генерация уникальных чисел", func(t *testing.T) {
		ctx := context.Background()
		ch := randomIntGenerator(ctx)

		values := make(map[int]bool)
		for range 100 {
			val := <-ch
			values[val] = true
		}

		if len(values) < 2 {
			t.Errorf("expected unique values, got %d", len(values))
		}
	})

	t.Run("отмена контекста", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		ch := randomIntGenerator(ctx)

		count := 0
		for range 100 {
			select {
			case _, ok := <-ch:
				if ok {
					count++
				}
			case <-time.After(1 * time.Second):
				t.Fatal("timeout on get value from channel")
			}
		}

		cancel()

		if count != 100 {
			t.Errorf("invalid count. Expected 100 values got %d", count)
		}

		// одно значение все равно остается из-за цикла в randomIntGenerator
		<-ch
		select {
		case _, ok := <-ch:
			if ok {
				t.Fatal("channel must be closed after cancel context")
			}
		case <-time.After(1 * time.Second):
			t.Fatal("channel doesn't close after cancel context")
		}
	})
}
