package main

import "fmt"


func main(){


	var media float64 = 10

	if(media==10){
		fmt.Println("Genio")
	}else if(media>=9 ){
		fmt.Println("Otimo")
	} else if(media>=8){
		fmt.Println("Bom")
	}else if(media>=7){
		fmt.Println("Na media")
	}else if(media>=5){
		fmt.Println("Em recuperacao")
	} else{
		fmt.Println("Reprovado")
	}
}
