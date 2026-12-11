package main

import "fmt"

func main(){


	nomes:= []string{"Batman"}

	nomes = append(nomes, "Corinha")
	nomes = append(nomes, "Robin")

	fmt.Println(nomes)
}
