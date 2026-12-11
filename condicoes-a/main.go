package main

import "fmt"

func main(){

	var media float64 = 8
	var faltas int64 = 3

	if(faltas>10){
		fmt.Println("Reprovado(a) por falta")
	}else{
		if(media>=7){
			fmt.Println("Aprovado(a)")
		}else{
			fmt.Println("Reprovado(a)")
		}
	}

}
