package main

import (
	"cmp"
	"fmt"
	"slices"
)

func main() {
	strs := []string{"avasda", "aasda", "ab"}

	lenCmp := func(a, b string) int {
		return cmp.Compare(len(a), len(b))
	}

	slices.SortFunc(strs, lenCmp)

	fmt.Println(strs)

	type Person struct {
		name string
		age  int
	}

	people := []Person{
		Person{name: "Jax", age: 23},
		Person{name: "Bob", age: 35},
		Person{name: "Mar", age: 12},
	}

	slices.SortFunc(people, func(a, b Person) int {
		return cmp.Compare(a.age, b.age)
	})

	fmt.Println(people)
}
