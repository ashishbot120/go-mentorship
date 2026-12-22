package main

import (
	"cmp"
	"fmt"
)

func Largest[T cmp.Ordered](items []T) (T, bool) {
	if len(items) == 0 {
		var zero T
		return zero, false
	}
	maxVal := items[0]
	for _, item := range items[1:] {
		if item > maxVal {
			maxVal = item
		}
	}
	return maxVal, true
}

func Filter[T any](items []T, keep func(T) bool) []T {
	result := []T{}
	for _, item := range items {
		if keep(item) {
			result = append(result, item)
		}
	}
	return result
}

func main() {
	fmt.Println(Largest([]int{4, 9, 2}))
	fmt.Println(Largest([]string{"go", "rust", "c"}))
	fmt.Println(Largest([]int{}))
	fmt.Println(Filter([]int{1, 2, 3, 4, 5, 6}, func(n int) bool { return n%2 == 0 }))
}
