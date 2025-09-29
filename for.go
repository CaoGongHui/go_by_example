package main

import (
	"fmt"
)

func main() {
	// 你好啊
	i := 1
	for i < 3 {
		fmt.Println(i)
		i++
	}
	for i := 0; i < 5; i++ {
		fmt.Println(i)
	}
	for {
		fmt.Println("infinite loop")
		break
	}
	for n := range 6 {
		if n%2 == 0 {
			continue
		}
		fmt.Println(n)
	}
}
