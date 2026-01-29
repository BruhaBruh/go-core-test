package main

import (
	"slices"
	"testing"
)

func TestGetIntersections(t *testing.T) {
	tests := []struct {
		name          string
		first         []int
		second        []int
		expectedBool  bool
		expectedSlice []int
	}{
		{
			name:          "пустые данные",
			first:         []int{},
			second:        []int{},
			expectedBool:  false,
			expectedSlice: []int{},
		},
		{
			name:          "заполненный первый слайс",
			first:         []int{1, 2, 3},
			second:        []int{},
			expectedBool:  false,
			expectedSlice: []int{},
		},
		{
			name:          "заполненный второй слайс",
			first:         []int{},
			second:        []int{1, 2, 3},
			expectedBool:  false,
			expectedSlice: []int{},
		},
		{
			name:          "заполненные слайсы без пересечений",
			first:         []int{1, 2, 3},
			second:        []int{4, 5, 6},
			expectedBool:  false,
			expectedSlice: []int{},
		},
		{
			name:          "заполненные слайсы c пересечениями",
			first:         []int{1, 2, 3, 4, 5, 6},
			second:        []int{10, 8, 3, 4, 3},
			expectedBool:  true,
			expectedSlice: []int{3, 4},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bool, slice := getIntersections(tt.first, tt.second)
			if bool != tt.expectedBool {
				t.Errorf("invalid bool. Expected %t got %t", tt.expectedBool, bool)
			}

			for _, v := range slice {
				if !slices.Contains(tt.expectedSlice, v) {
					t.Errorf("value is invalid, expected not contains value %d", v)
				}
			}

			for _, v := range tt.expectedSlice {
				if !slices.Contains(slice, v) {
					t.Errorf("value is invalid, value not contains expected %d", v)
				}
			}
		})
	}
}
