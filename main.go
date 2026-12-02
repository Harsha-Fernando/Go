package main

import "fmt"

func main() {
	fmt.Println(sum(4,5));
	_,msg:=check(5);
	fmt.Println(msg);
}

func sum(a int, b int) string{
	return fmt.Sprintf("Sum is %d",a+b);
}

func check(a int) (bool,string){
	if a>0 {
		return true,"greater than 0"
	}
	return false,"less than or equal to 0"
}