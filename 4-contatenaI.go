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

	/*
		%s = tipo string
		%d = tipo inteiro
		%f = tipo float (Para definir a quantidade de casas decimais apos a virgula é importante definir a quantidade desta maneira %.<QuantidadeDeCasasImpressas>f Ex: %.2f)
		%v = tipo boolean
	*/

	fmt.Println("\nDados Pessoais:\n")
	fmt.Printf("Nome: %s \n", nome)
	fmt.Printf("Idade: %d \n", idade)
	fmt.Printf("Altura %.2f \n", altura)
	fmt.Printf("Maior de Idade: %v \n", maiorDeIdade)
}
