package main

import "fmt"

func main() {

	var nota float64

	fmt.Println("Digite uma nota (0 a 10):")
	fmt.Scan(&nota)

	if nota < 0 || nota > 10 {
		fmt.Println("Nota invalida, digite uma nota valida")
	} else if nota >= 9 {
		fmt.Println("Aprovado com excelencia")
	} else if nota >= 7 {
		fmt.Println("Aprovado parabens")
	} else if nota >= 5 {
		fmt.Println("Aprovado")
	} else {
		fmt.Println("Reprovado")
	}
}
