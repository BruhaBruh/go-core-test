package main

import (
	"slices"
	"testing"
)

func makeTestChan[T any](vals ...T) <-chan T {
	ch := make(chan T, len(vals))
	defer close(ch)
	for _, v := range vals {
		ch <- v
	}
	return ch
}

func TestMergeChannels(t *testing.T) {
	tests := []struct {
		name     string
		input    [][]int
		expected []int
	}{
		{
			name: "два канала",
			input: [][]int{
				{1, 2, 3},
				{4, 5},
			},
			expected: []int{1, 2, 3, 4, 5},
		},
		{
			name: "три канала",
			input: [][]int{
				{1},
				{2},
				{3},
			},
			expected: []int{1, 2, 3},
		},
		{
			name: "с одним пустым каналом",
			input: [][]int{
				{},
				{7, 8},
			},
			expected: []int{7, 8},
		},
		{
			name: "с пустыми каналами",
			input: [][]int{
				{},
				{},
			},
			expected: []int{},
		},
		{
			name:     "без каналов",
			input:    [][]int{},
			expected: []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var chans []<-chan int
			for _, arr := range tt.input {
				chans = append(chans, makeTestChan(arr...))
			}

			merged := mergeChannels(chans...)

			result := make([]int, 0, len(tt.expected))
			for v := range merged {
				result = append(result, v)
			}

			slices.Sort(result)
			slices.Sort(tt.expected)

			if !slices.Equal(result, tt.expected) {
				t.Fatalf("invalid result. Expected %v got %v", tt.expected, result)
			}
		})
	}
}

func TestMergeChannels_MixedBuffers(t *testing.T) {
	unbuf := make(chan int)
	buf := make(chan int, 3)
	expected := []int{1, 2, 3, 4, 5}

	go func() {
		defer close(unbuf)
		unbuf <- 1
		unbuf <- 2
	}()

	go func() {
		defer close(buf)
		buf <- 3
		buf <- 4
		buf <- 5
	}()

	merged := mergeChannels(buf, unbuf)

	result := make([]int, 0, len(expected))
	for v := range merged {
		result = append(result, v)
	}

	slices.Sort(result)
	slices.Sort(expected)

	if !slices.Equal(result, expected) {
		t.Fatalf("invalid result. Expected %v got %v", expected, result)
	}
}
