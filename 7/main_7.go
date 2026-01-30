package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
)

func main() {
	firstCh := make(chan int)
	secondCh := make(chan int, 3)

	go func() {
		defer close(firstCh)
		for range 2 {
			firstCh <- rand.Int()
		}
	}()

	go func() {
		defer close(secondCh)
		for range 3 {
			secondCh <- rand.Int()
		}
	}()

	merged := mergeChannels(firstCh, secondCh)

	for v := range merged {
		fmt.Println(v)
	}
}

func mergeChannels[T any](channels ...<-chan T) <-chan T {
	outCh := make(chan T)
	var wg sync.WaitGroup

	wg.Add(len(channels))

	for _, ch := range channels {
		go func(c <-chan T) {
			defer wg.Done()
			for v := range c {
				outCh <- v
			}
		}(ch)
	}

	go func() {
		wg.Wait()
		close(outCh)
	}()

	return outCh
}
