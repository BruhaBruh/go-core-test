package main

import "fmt"

func main() {
	slice1 := []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"}
	slice2 := []string{"banana", "date", "fig"}

	result := filterOnlyInFirstInSlice(slice1, slice2)

	fmt.Printf("%v\n", result)
}

func filterOnlyInFirstInSlice(first []string, second []string) []string {
	resultMap := make(map[string]struct{}, len(first))
	for _, v := range first {
		resultMap[v] = struct{}{}
	}
	for _, v := range second {
		delete(resultMap, v)
	}
	result := make([]string, 0, len(first))
	for k, _ := range resultMap {
		result = append(result, k)
	}
	return result
}
