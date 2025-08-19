package main

import "fmt"

func main() {
	var nome string
	var idade int
	var altura float64
	var maiorDeIdade bool

	fmt.Println("informe seu nome:")
	fmt.Scan(&nome)

	fmt.Println("Informe sua idade:")
	fmt.Scan(&idade)

	fmt.Println("Informe sua altura:")
	fmt.Scan(&altura)

	if idade >= 18 {
		maiorDeIdade = true
	} else {
		maiorDeIdade = false
	}

	fmt.Println(nome)
	fmt.Println(idade)
	fmt.Println(altura)
	fmt.Println(maiorDeIdade)
}
