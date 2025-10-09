package main

import (
	"fmt"
	"slices"
)

func main() {
	strs := []string{"av", "aa", "ab"}
	slices.Sort(strs)
	fmt.Println("Strings:", strs)

	ints := []int{7, 3, 5}
	slices.Sort(ints)
	fmt.Println("Ints: ", ints)

	s := slices.IsSorted(ints)

	fmt.Println("Sorted: ", s)

}
