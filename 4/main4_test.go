package main

import (
	"slices"
	"testing"
)

func TestFilterOnlyInFirstInSlice(t *testing.T) {
	tests := []struct {
		name     string
		first    []string
		second   []string
		expected []string
	}{
		{
			name:     "пустые слайсы",
			first:    []string{},
			second:   []string{},
			expected: []string{},
		},
		{
			name:     "только заполненный первый слайс",
			first:    []string{"a", "b", "c"},
			second:   []string{},
			expected: []string{"a", "b", "c"},
		},
		{
			name:     "только заполненный второй слайс",
			first:    []string{},
			second:   []string{"a", "b", "c"},
			expected: []string{},
		},
		{
			name:     "одинаково заполненные слайсы",
			first:    []string{"a", "b", "c"},
			second:   []string{"a", "b", "c"},
			expected: []string{},
		},
		{
			name:     "по разному заполненные слайсы",
			first:    []string{"a", "c", "f", "test"},
			second:   []string{"a", "b", "c"},
			expected: []string{"f", "test"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := filterOnlyInFirstInSlice(tt.first, tt.second)
			if len(tt.expected) != len(value) {
				t.Errorf("invalid slice size. Expected %d got %d", len(tt.expected), len(value))
			}

			for _, v := range value {
				if !slices.Contains(tt.expected, v) {
					t.Errorf("value is invalid, expected not contains value %s", v)
				}
			}

			for _, v := range tt.expected {
				if !slices.Contains(value, v) {
					t.Errorf("value is invalid, value not contains expected %s", v)
				}
			}
		})
	}
}
