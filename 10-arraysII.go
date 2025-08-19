package main

import "fmt"

func main() {

	var frutas = [5]string{"Maça", "Banana", "Uva", "Amora", "Manga"}

	fmt.Println("Array de frutas: ", frutas)

	// Para pegar uma posição especifica dentro do array
	fmt.Println("Array de frutas: ", frutas[2])

	fmt.Println("Array de frutas: ", frutas[0:2])
}
