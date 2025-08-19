package main

import (
	"fmt"
	"strings"
)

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

	var sb strings.Builder

	fmt.Println("\nDados Pessoais:\n")
	sb.WriteString(fmt.Sprintf("Nome: %s \n", nome))
	sb.WriteString(fmt.Sprintf("Idade: %d \n", idade))
	sb.WriteString(fmt.Sprintf("Altura %.2f \n", altura))
	sb.WriteString(fmt.Sprintf("Maior de Idade: %v \n", maiorDeIdade))

	//Impressão
	fmt.Println(sb.String())
}
