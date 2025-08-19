package main

import "fmt"

func main() {

	var idade int

	fmt.Println("Informe sua idade: ")
	fmt.Scan(&idade)

	if idade >= 18 {
		fmt.Print("Parabens, voce atingiu a maioridade")
	} else {
		fmt.Print("Voce ainda é menor de idade")
	}
}
