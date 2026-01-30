package main

import (
	"math/rand/v2"
	"testing"
)

func TestStringIntMap_Add(t *testing.T) {
	tests := []struct {
		name  string
		value map[string]int
	}{
		{
			name:  "пустые данные",
			value: map[string]int{},
		},
		{
			name: "несколько ключей",
			value: map[string]int{
				"a":    rand.Int(),
				"b":    rand.Int(),
				"test": rand.Int(),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stringIntMap := NewStringIntMap()

			for k, v := range tt.value {
				stringIntMap.Add(k, v)
			}

			for k, v := range stringIntMap.data {
				if tt.value[k] != v {
					t.Errorf("invalid map data at key %s. Expected %d got %d", k, tt.value[k], stringIntMap.data[k])
				}
			}
		})
	}
}

func TestStringIntMap_Add_DuplicateKey(t *testing.T) {
	stringIntMap := NewStringIntMap()

	stringIntMap.Add("a", 123)
	stringIntMap.Add("a", 1)

	if len(stringIntMap.data) != 1 {
		t.Errorf("invalid map size. Expected 1 got %d", len(stringIntMap.data))
	}

	if stringIntMap.data["a"] != 1 {
		t.Errorf("invalid map data at key a. Expected 1 got %d", stringIntMap.data["a"])
	}
}

func TestStringIntMap_Remove(t *testing.T) {
	tests := []struct {
		name          string
		stringIntMap  *StringIntMap
		deleteKey     string
		expectedValue map[string]int
	}{
		{
			name:          "пустые данные",
			stringIntMap:  NewStringIntMap(),
			deleteKey:     "never-exists",
			expectedValue: map[string]int{},
		},
		{
			name: "пара ключей",
			stringIntMap: &StringIntMap{
				data: map[string]int{
					"a": 1,
					"b": 2,
				},
			},
			deleteKey: "a",
			expectedValue: map[string]int{
				"b": 2,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.stringIntMap.Remove(tt.deleteKey)

			if len(tt.stringIntMap.data) != len(tt.expectedValue) {
				t.Errorf("invalid map size. Expected %d got %d", len(tt.expectedValue), len(tt.stringIntMap.data))
			}

			for k, v := range tt.stringIntMap.data {
				if tt.expectedValue[k] != v {
					t.Errorf("invalid map data at key %s. Expected %d got %d", k, tt.expectedValue[k], tt.stringIntMap.data[k])
				}
			}
		})
	}
}

func TestStringIntMap_Copy(t *testing.T) {
	tests := []struct {
		name          string
		stringIntMap  *StringIntMap
		expectedValue map[string]int
	}{
		{
			name:          "пустые данные",
			stringIntMap:  NewStringIntMap(),
			expectedValue: map[string]int{},
		},
		{
			name: "пара ключей",
			stringIntMap: &StringIntMap{
				data: map[string]int{
					"a": 1,
					"b": 2,
				},
			},
			expectedValue: map[string]int{
				"a": 1,
				"b": 2,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			copy := tt.stringIntMap.Copy()

			if len(copy) != len(tt.expectedValue) {
				t.Errorf("invalid map size. Expected %d got %d", len(tt.expectedValue), len(copy))
			}

			for k, v := range copy {
				if tt.expectedValue[k] != v {
					t.Errorf("invalid map data at key %s. Expected %d got %d", k, tt.expectedValue[k], copy[k])
				}
			}

			copy["never-exists-in-test-case"] = 2
			if tt.stringIntMap.data["never-exists-in-test-case"] == 2 {
				t.Errorf("copy not work. got same map")
			}
		})
	}
}

func TestStringIntMap_Exists(t *testing.T) {
	tests := []struct {
		name          string
		stringIntMap  *StringIntMap
		key           string
		expectedValue bool
	}{
		{
			name:          "пустые данные",
			stringIntMap:  NewStringIntMap(),
			key:           "a",
			expectedValue: false,
		},
		{
			name: "пара ключей",
			stringIntMap: &StringIntMap{
				data: map[string]int{
					"a": 1,
					"b": 2,
				},
			},
			key:           "a",
			expectedValue: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exists := tt.stringIntMap.Exists(tt.key)

			if exists != tt.expectedValue {
				t.Errorf("invalid exists. Expected %t got %t", tt.expectedValue, exists)
			}
		})
	}
}

func TestStringIntMap_Get(t *testing.T) {
	tests := []struct {
		name           string
		stringIntMap   *StringIntMap
		key            string
		expectedValue  int
		expectedExists bool
	}{
		{
			name:           "пустые данные",
			stringIntMap:   NewStringIntMap(),
			key:            "a",
			expectedValue:  0,
			expectedExists: false,
		},
		{
			name: "пара ключей",
			stringIntMap: &StringIntMap{
				data: map[string]int{
					"a": 1,
					"b": 2,
				},
			},
			key:            "a",
			expectedValue:  1,
			expectedExists: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value, ok := tt.stringIntMap.Get(tt.key)

			if value != tt.expectedValue {
				t.Errorf("invalid value. Expected %d got %d", tt.expectedValue, value)
			}
			if ok != tt.expectedExists {
				t.Errorf("invalid exists. Expected %t got %t", tt.expectedExists, ok)
			}
		})
	}
}
