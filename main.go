package main

import "fmt"

func main() {
	number:= 10;
	switch number {
	case 1:
		fmt.Println("one");
	case 2:
		fmt.Println("Two");
	default:
		fmt.Println("Not 1 or 2");
	}
}