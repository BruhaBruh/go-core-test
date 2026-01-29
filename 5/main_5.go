package main

import "fmt"

func main() {
	a := []int{65, 3, 58, 678, 64}
	b := []int{64, 2, 3, 43}

	ok, result := getIntersections(a, b)
	fmt.Printf("%t %v\n", ok, result)
}

func getIntersections(first []int, second []int) (bool, []int) {
	resultMap := make(map[int]int)
	for _, v := range first {
		// resultMap[v] + 1 в любом случае вернет нужное значение,
		// так как при отсутсвии значения по ключу мапа вернет 0
		resultMap[v] = resultMap[v] + 1
	}
	for _, v := range second {
		resultMap[v] = resultMap[v] + 1
	}
	// Из-за любой длины лучше будет на лету выдавать capacity, чтобы не использовать кучу ненужной памяти
	result := []int{}
	for k, v := range resultMap {
		if v > 1 {
			result = append(result, k)
		}
	}
	return len(result) > 0, result
}
