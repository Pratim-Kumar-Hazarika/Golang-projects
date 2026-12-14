// Union of two slices
package main

import "fmt"

func main() {
	a1 := []int{1, 2, 3, 4}
	b1 := []int{1, 4, 5, 9}
	results := union(a1, b1)

	fmt.Println(results)
}

func union(a, b []int) []int {
	m := make(map[int]bool)

	for _, v := range a {
		m[v] = true
	}

	for _, v := range b {
		m[v] = true
	}

	results := []int{}

	for k := range m {
		results = append(results, k)
	}
	return results
}
