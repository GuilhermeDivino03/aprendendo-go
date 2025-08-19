package main

import "fmt"

func main() {

	var nota int

	fmt.Println("Digite uma nota:")
	fmt.Scan(&nota)

	switch {
	case nota >= 9:
		fmt.Println("Classificação: A - Excelente")
	case nota >= 7:
		fmt.Println("Classificação: B - Parabens")
	case nota >= 5:
		fmt.Println("Classificação: C - Regular")
	case nota >= 3:
		fmt.Println("Classificação: D - Insuficiente")
	case nota >= 0:
		fmt.Println("Classificação: E - Reprovado")
	default:
		fmt.Println("Nota invalida, digite uma nota entre 0 e 10")
	}
}
