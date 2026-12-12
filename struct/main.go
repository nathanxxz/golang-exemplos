package main

import "fmt"



type Pessoa struct {
	nome string
	idade int
}


func main(){
	pessoa1 := Pessoa{
		nome: "Batman",
		idade: 10,
	}

	pessoa2 := Pessoa{
		nome: "Robin",
		idade: 10,
	}

	fmt.Println(pessoa1)
	fmt.Println(pessoa2)
}
