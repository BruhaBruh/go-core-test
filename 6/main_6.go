package main

import (
	"context"
	"fmt"
	"math/rand/v2"
)

func main() {
	ctx := context.Background()
	intGenerator := randomIntGenerator(ctx)

	for range 5 {
		fmt.Println(<-intGenerator)
	}
}

func randomIntGenerator(ctx context.Context) <-chan int {
	ch := make(chan int)

	go func() {
		defer close(ch)
		for {
			select {
			case <-ctx.Done():
				return
			case ch <- rand.Int():
			}
		}
	}()

	return ch
}
