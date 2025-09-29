package main

import (
	"fmt"
)

type person struct {
	name string
	age  int
}

func newPerson(name string) *person {
	p := person{name: name}
	p.age = 32
	return &p
}

func main() {
	fmt.Println(person{"Bod", 32})

	fmt.Println(person{name: "alice", age: 31})

	fmt.Println(person{name: "Fred"})

	fmt.Println(&person{name: "Anne", age: 42})

	fmt.Println(newPerson("John"))

	s := person{name: "Sean", age: 50}
	fmt.Println(s.name)

	sp := &s
	fmt.Println(sp.age)
	sp.age = 51
	fmt.Println(sp.age)

	dog := struct {
		name   string
		isGood bool
	}{
		"Rex",
		true,
	}
	fmt.Println(dog)
}
