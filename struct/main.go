package main

import "fmt"

func main(){

	p := Person{
		name:"John",
		age:30,
		alive: true,
	}

	fmt.Printf("%+v",p)
	
}

type Person struct{
	name string
	age int
	alive bool
}