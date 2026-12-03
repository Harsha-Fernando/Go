package main

import "fmt"

func main(){
	numbers := map[int]string{
		1:"One",
		2:"Two",
	}

	for num,let := range numbers{
		fmt.Printf("%d = %s\n",num,let)
	}

	// Struct

	type Person struct{
		Name string
		Age int
	}

	p := Person{Name:"harvy",Age:43}
	fmt.Println(p.Name)

	// Slices

	people := []Person{
		Person{Name:"David",Age:33},
		Person{Name:"John",Age:43},
	}

	people = append(people, Person{Name:"Steve",Age:50})

	for _,b := range people{
		fmt.Printf("%s %d\n",b.Name,b.Age)
	}
}