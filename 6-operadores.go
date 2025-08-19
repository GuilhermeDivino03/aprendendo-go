package main

import "fmt"

func main() {
	var numeroUm, numeroDois int

	fmt.Println("Informe o primeiro numero:")
	fmt.Scan(&numeroUm)

	fmt.Println("Informe o segundo numero:")
	fmt.Scan(&numeroDois)

	// Com a utilização do := não é necessario especificar o tipo da variavel, o proprio complicador interpreta e chega no resultado
	soma := numeroUm + numeroDois
	subtracao := numeroUm - numeroDois
	multiplicacao := numeroUm * numeroDois
	divisao := numeroUm / numeroDois
	// Responsavel por pegar o resto da divisão
	modulo := numeroUm % numeroDois

	fmt.Printf("A soma de %d + %d é %d\n", numeroUm, numeroDois, soma)
	fmt.Printf("A subtração de %d - %d é %d\n", numeroUm, numeroDois, subtracao)
	fmt.Printf("A multiplicação de %d * %d é %d\n", numeroUm, numeroDois, multiplicacao)
	fmt.Printf("A divisão de %d / %d é %d\n", numeroUm, numeroDois, divisao)
	fmt.Printf("O Resto da divisão de %d / %d é %d\n", numeroUm, numeroDois, modulo)

	//Atribuição
	numeroUm += 1 //numeroUm = numeroUm + 1
	numeroUm -= 1 //numeroUm = numeroUm - 1
	numeroUm *= 1 //numeroUm = numeroUm * 1
	numeroUm /= 1 //numeroUm = numeroUm / 1

	//Comparação
	// Verifica se um numero é maior que o outro
	bigger := numeroUm > numeroDois
	// Verifica se um numero é menor que o outro
	smaller := numeroUm < numeroDois
	// Verifica a igualdade entre dois numeros
	equal := numeroUm == numeroDois
	// Verifica se um numero é diferente do outro
	different := numeroUm != numeroDois
	// Verifica se o numero é maior ou igual ao outro
	biggerEqual := numeroUm >= numeroDois
	// Verifica se o numero é menor ou igual ao outro
	smallerEqual := numeroUm <= numeroDois

	// Um igual é atribuição dois iguais é comparação

	fmt.Println("Valor final do numero um", numeroUm)

	fmt.Printf("O numero %d é maior que %d?  %v\n", numeroUm, numeroDois, bigger)
	fmt.Printf("O numero %d é menor que %d? %v\n", numeroUm, numeroDois, smaller)
	fmt.Printf("O numero %d é igual ao numero %d? %v\n", numeroUm, numeroDois, equal)
	fmt.Printf("O numero %d é diferente de %d? %v\n", numeroUm, numeroDois, different)
	fmt.Printf("O numero %d é maior ou igual a %d? %v\n", numeroUm, numeroDois, biggerEqual)
	fmt.Printf("O numero %d é menor ou igual a %d? %v\n", numeroUm, numeroDois, smallerEqual)
}
