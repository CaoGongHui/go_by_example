package main

import (
	"fmt"
)

func main() {
	var a [5]int
	fmt.Println("emp: ", a)

	a[4] = 100
	fmt.Println("set", a)
	fmt.Println("get", a[4])

	b := [5]int{1, 2, 3, 4, 5}
	fmt.Println("b: ", b)

	b = [...]int{1, 2, 3, 4, 5}
	fmt.Println("b: ", b)

	b = [...]int{100, 3: 200, 500}
	fmt.Println("b: ", b)

	var twoD [2][3]int
	for i := range 2 {
		for j := range 3 {
			twoD[i][j] = i + j
		}
	}
	fmt.Println("twoD: ", twoD)

	twoD = [2][3]int{
		{0, 1, 2},
		{3, 4, 5},
	}
	fmt.Println("twoD: ", twoD)
}
