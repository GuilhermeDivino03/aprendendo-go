package main

import "fmt"

func main() {
	var numero int

	fmt.Println("Informe um numero:")
	fmt.Scan(&numero)

	if numero > 0 {
		fmt.Println("O numero é positivo")
	} else if numero < 0 {
		fmt.Println("o numero é negativo")
	} else {
		fmt.Println("O numero é 0")
	}

	if numero%2 == 0 {
		fmt.Println("O numero é par")
	} else {
		fmt.Println("O numero é impar")
	}
}
