package main

import "fmt"


func helloWord(){
	fmt.Println("Hello word")
}

func mensagem(nome string){
	if(nome == "Batman"){
		fmt.Println("Seja bem vindo")
	}else{
		fmt.Println("Sai dai cachorro")
	}
}

func somar(numeroUm int, numeroDois int) int{
	return numeroUm + numeroDois
}

func main(){
	helloWord()
	mensagem("Robin")
	fmt.Println(somar(1,1))
}