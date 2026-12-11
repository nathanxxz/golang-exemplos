package main

import "fmt"

func main() {

	var media float32 = 8

	switch {
	case media >= 7:
		fmt.Println("Aprovado")
	case media<=7:
		fmt.Println("Reprovado")
	
	default:
		fmt.Println("Invalido")

	}
}