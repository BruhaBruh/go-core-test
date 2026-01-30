package main

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

func TestFillSliceWithRandomValues(t *testing.T) {
	slice := make([]int, 128)
	fillSliceWithRandomValues(slice)
	for i, v := range slice {
		typeString := fmt.Sprintf("%T", v)
		if typeString != "int" {
			t.Errorf("slice value at %d index has invalid value. Expected int got %T", i, v)
		}
	}
}

func TestSliceExample(t *testing.T) {
	tests := []struct {
		name          string
		slice         []int
		expectedSlice []int
	}{
		{
			name:          "пустой слайс",
			slice:         []int{},
			expectedSlice: []int{},
		},
		{
			name:          "слайс с нечетными числами",
			slice:         []int{-1, 1, 123},
			expectedSlice: []int{},
		},
		{
			name:          "слайс с четными числами",
			slice:         []int{4, -2, 2, 128},
			expectedSlice: []int{4, -2, 2, 128},
		},
		{
			name:          "слайс с разными числами",
			slice:         []int{-1, 4, 123, -2, 1, 2, 128},
			expectedSlice: []int{4, -2, 2, 128},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newSlice := sliceExample(tt.slice)
			if len(newSlice) != len(tt.expectedSlice) {
				t.Errorf("length of slice is invalid. Expetected %d got %d", len(tt.expectedSlice), len(newSlice))
			}
			for i, v := range newSlice {
				if v != tt.expectedSlice[i] {
					t.Errorf("value is invalid. Expected %d got %d", tt.expectedSlice[i], v)
				}
			}
		})
	}
}

func TestAddElements(t *testing.T) {
	tests := []struct {
		name          string
		slice         []int
		value         int
		expectedSlice []int
	}{
		{
			name:          "пустой слайс",
			slice:         []int{},
			value:         0,
			expectedSlice: []int{0},
		},
		{
			name:          "слайс с 10 элементами",
			slice:         []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9},
			value:         3463463,
			expectedSlice: []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 3463463},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newSlice := addElements(tt.slice, tt.value)
			if len(newSlice) != len(tt.expectedSlice) {
				t.Errorf("length of slice is invalid. Expetected %d got %d", len(tt.expectedSlice), len(newSlice))
			}
			for i, v := range newSlice {
				if v != tt.expectedSlice[i] {
					t.Errorf("value is invalid. Expected %d got %d", tt.expectedSlice[i], v)
				}
			}
			if len(tt.slice) > 0 {
				val := rand.Int()
				newSlice[0] = val
				if newSlice[0] == tt.slice[0] {
					t.Errorf("slice is not new")
				}
			}
		})
	}
}

func TestCopySlice(t *testing.T) {
	tests := []struct {
		name  string
		slice []int
	}{
		{
			name:  "пустой слайс",
			slice: []int{},
		},
		{
			name:  "слайс с данными",
			slice: []int{-12, 4563, -2, 3, 1231},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newSlice := copySlice(tt.slice)
			if len(newSlice) != len(tt.slice) {
				t.Errorf("length of slice is invalid. Expetected %d got %d", len(tt.slice), len(newSlice))
			}
			for i, v := range newSlice {
				if v != tt.slice[i] {
					t.Errorf("value is invalid. Expected %d got %d", tt.slice[i], v)
				}
			}
			if len(newSlice) > 0 {
				val := rand.Int()
				newSlice[0] = val
				if newSlice[0] == tt.slice[0] {
					t.Errorf("slice is not new")
				}
			}
		})
	}
}

func TestRemoveElement(t *testing.T) {
	tests := []struct {
		name          string
		slice         []int
		index         int
		expectedSlice []int
	}{
		{
			name:          "негативный индекс",
			slice:         []int{1, 2, 3},
			index:         -1,
			expectedSlice: []int{1, 2, 3},
		},
		{
			name:          "индекс вне слайса",
			slice:         []int{1, 2, 3},
			index:         124124,
			expectedSlice: []int{1, 2, 3},
		},
		{
			name:          "удаление из слайса с 1 элементом",
			slice:         []int{1},
			index:         0,
			expectedSlice: []int{},
		},
		{
			name:          "удаление первого элемента",
			slice:         []int{1, 2, 3},
			index:         0,
			expectedSlice: []int{2, 3},
		},
		{
			name:          "удаление последнего элемента",
			slice:         []int{1, 2, 3},
			index:         2,
			expectedSlice: []int{1, 2},
		},
		{
			name:          "удаление элемента",
			slice:         []int{1, 2, 3, 4, 5, 6, 7, 8},
			index:         4,
			expectedSlice: []int{1, 2, 3, 4, 6, 7, 8},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newSlice := removeElement(tt.slice, tt.index)
			if len(newSlice) != len(tt.expectedSlice) {
				t.Errorf("length of slice is invalid. Expetected %d got %d", len(tt.expectedSlice), len(newSlice))
			}
			for i, v := range newSlice {
				if v != tt.expectedSlice[i] {
					t.Errorf("value is invalid. Expected %d got %d", tt.expectedSlice[i], v)
				}
			}
			if len(newSlice) > 0 {
				val := rand.Int()
				newSlice[0] = val
				if newSlice[0] == tt.slice[0] {
					t.Errorf("slice is not new")
				}
			}
		})
	}
}
