package main

import (
	"fmt"
	"math/rand/v2"
)

const amountOfNumbers = 10

func main() {
	originalSlice := make([]int, amountOfNumbers)
	fillSliceWithRandomValues(originalSlice)

	evenSlice := sliceExample(originalSlice)
	withAdded := addElements(evenSlice, 1)
	withoutFirst := removeElement(withAdded, 0)

	fmt.Printf("%v\n", originalSlice)
	fmt.Printf("%v\n", evenSlice)
	fmt.Printf("%v\n", withAdded)
	fmt.Printf("%v\n", withoutFirst)
}

func fillSliceWithRandomValues(slice []int) {
	for i := range len(slice) {
		slice[i] = rand.Int()
	}
}

func sliceExample(slice []int) []int {
	newSlice := []int{}
	for _, v := range slice {
		if v&1 == 0 {
			newSlice = append(newSlice, v)
		}
	}
	return newSlice
}

func addElements(slice []int, value int) []int {
	newSlice := make([]int, len(slice)+1)
	// если писать с уже существующими инструментами, то цикл можно заменить
	// copy(newSlice, slice)
	for i, v := range slice {
		newSlice[i] = v
	}
	newSlice[len(slice)] = value
	return newSlice
}

// На самом деле бесполезная функция при существовании copy()
func copySlice(slice []int) []int {
	newSlice := make([]int, len(slice))
	for i, v := range slice {
		newSlice[i] = v
	}
	return newSlice
}

func removeElement(slice []int, index int) []int {
	newSliceLength := len(slice) - 1
	if index < 0 || index >= len(slice) {
		newSliceLength = len(slice)
	}
	newSlice := make([]int, 0, newSliceLength)
	for i, v := range slice {
		if i == index {
			continue
		}
		newSlice = append(newSlice, v)
	}
	return newSlice
}
