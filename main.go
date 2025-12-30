package main

import (
	"fmt"
	"slices"
	"sort"
)

func main() {
	var a = []int{5, 1, 2, 5}
	var b = []int{4, 2, 5, 1, 1, 2}

	sorted_a := make([]int, len(a))
	sorted_b := make([]int, len(b))

	copy(sorted_a, a)
	copy(sorted_b, b)

	sort.Ints(sorted_a)
	sort.Ints(sorted_b)

	unique_a := slices.Compact(sorted_a)
	unique_b := slices.Compact(sorted_b)

	fmt.Println(unique_a, unique_b)

	var crossed []int
	for _, i := range unique_a {
		for _, i2 := range unique_b {
			if i == i2 {
				crossed = append(crossed, i)
			}
		}
	}

	fmt.Println(crossed)

	sorted_ab := append(unique_a, unique_b...)
	sort.Ints(sorted_ab)
	unique_ab := slices.Compact(sorted_ab)
	fmt.Println(unique_ab)

}
