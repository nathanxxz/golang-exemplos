package main

import "fmt"


func main(){


	var numero int64 = 10

	if num := numero; num % 2 == 0{
		fmt.Println("Par")
	}else{
		fmt.Println("Impar")
	}
}
