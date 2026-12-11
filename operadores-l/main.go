package main

import "fmt"

func main(){


	var notaPor float64 = 7
	var notaMat float64 = 6

	fmt.Println("Operador E", notaMat>= 7 && notaPor >=7)
	fmt.Println("Operador OU", notaMat>= 7 || notaPor >=7)
	fmt.Println("Operador NOT", !true)

}
