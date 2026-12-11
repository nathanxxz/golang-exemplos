package main

import "fmt"


func main(){

	var media float64 = 9

	if(media>=7 || media<=10){
		fmt.Println("Aprovado e com folga")
	}else{
		fmt.Println(("Reprovado"))
	}
}