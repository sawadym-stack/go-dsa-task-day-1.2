package main

import "fmt"

func change(val *int){
	*val = 50
}

func main(){
	x:=10
	change(&x)
	fmt.Println(x)
}