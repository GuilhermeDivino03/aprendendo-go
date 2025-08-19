package main

import "fmt"

func main() {
	// Criando um slice vazio de inteiros
	var numeros []int

	//Adicionando elementos no slice
	numeros = append(numeros, 10, 20, 30, 40)
	numeros = append(numeros, 50)

	/*
		A diferença do slice para o array é a flexibilidade de criar um array vazio e ir adicionando elementos conforme o necessario
	*/

	fmt.Println(numeros)
}
