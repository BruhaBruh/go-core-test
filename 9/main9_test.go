package main

import (
	"math"
	"slices"
	"testing"
)

func TestConvertToCubedFloat64(t *testing.T) {
	tests := []struct {
		name     string
		input    []uint8
		expected []float64
	}{
		{
			name:     "пустые данные",
			input:    []uint8{},
			expected: []float64{},
		},
		{
			name:     "одно значенииие",
			input:    []uint8{2},
			expected: []float64{8},
		},
		{
			name:     "несколько значений",
			input:    []uint8{1, 3, 4},
			expected: []float64{1, 27, 64},
		},
		{
			name:     "максимальный uint8",
			input:    []uint8{255},
			expected: []float64{math.Pow(255, 3)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ch := make(chan uint8)
			outCh := convertToCubedFloat64(ch)

			go func() {
				for _, v := range tt.input {
					ch <- v
				}
				close(ch)
			}()

			result := make([]float64, 0, len(tt.expected))
			for v := range outCh {
				result = append(result, v)
			}

			if !slices.Equal(result, tt.expected) {
				t.Errorf("invalid result. Expected %v got %v", tt.expected, result)
			}
		})
	}
}
