package main

import "fmt"

type Person struct{
	Name string
	Age int
}

func main(){
	people := []Person{
		{Name:"John",Age:30},
		{Name:"Amir",Age:33},
	}

	people = append(people, Person{Name:"Fedora",Age:40})

	for _,name := range people{
		fmt.Println(name.Name)
	}

}