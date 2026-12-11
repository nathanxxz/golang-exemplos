package main

import "fmt"

func main(){


	var nomes [3] string

	nomes[0] = "Robin"
	nomes[1] = "Coringa"
	nomes[2] = "Super Choque"

	for i :=0; i<len(nomes); i++{
		fmt.Println(nomes[i])
	}

}
