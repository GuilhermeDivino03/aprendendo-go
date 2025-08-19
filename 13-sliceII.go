package main

import "fmt"

func main() {

	frutas := []string{"Maça", "Banana", "Uva", "Laranja"}
	// Pesquisar sobre para entender melhor
	subslice := frutas[1:4]

	fmt.Println("Subslice de frutas: ", subslice)
}
