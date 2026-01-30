package main

import (
	"fmt"
	"math"
)

func main() {
	input := make(chan uint8)

	output := convertToCubedFloat64(input)

	go func() {
		defer close(input)
		for _, v := range []uint8{2, 3, 4, 5} {
			input <- v
		}
	}()

	for v := range output {
		fmt.Println(v)
	}
}

func convertToCubedFloat64(ch <-chan uint8) <-chan float64 {
	result := make(chan float64)
	go func() {
		defer close(result)
		for v := range ch {
			result <- math.Pow(float64(v), 3)
		}
	}()
	return result
}
