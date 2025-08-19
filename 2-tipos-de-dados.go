package main

import "fmt"

func main() {
	// Tipo de dado inteiro
	var idade int = 21
	// Tipo de dado flutuante
	var altura float64 = 1.75
	// Tipo de dado booleano
	var maiorDeIdade bool = idade >= 18
	// Tipo de dado de texto
	var nome string = "Guilherme"

	fmt.Println("Dados pessoais: ")
	fmt.Println("Nome: ")
	fmt.Println(nome)
	fmt.Println("Idade: ")
	fmt.Println(idade)
	fmt.Println("Altura:")
	fmt.Println(altura)
	fmt.Println("Maior de idade:")
	fmt.Println(maiorDeIdade)

	// Verificar o tipo de dado de determinada variavel
	fmt.Println(fmt.Sprintf("%T", nome))
	fmt.Println(fmt.Sprintf("%T", idade))
	fmt.Println(fmt.Sprintf("%T", altura))
	fmt.Println(fmt.Sprintf("%T", maiorDeIdade))
}
