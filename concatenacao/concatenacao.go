package main

import "fmt"

func main(){

	var nome string = "super man"

	fmt.Println("Oi" + " " + nome)

	fmt.Println("Ola",nome)

	fmt.Printf("Ola %s\n",nome)

	concatenacao := fmt.Sprint(nome)
	fmt.Print(concatenacao)
}