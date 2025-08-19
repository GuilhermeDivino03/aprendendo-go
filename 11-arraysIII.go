package main

import "fmt"

func main() {
	var notas = [5]float64{5.5, 4.5, 8.8, 9.0, 10}

	soma := notas[0] + notas[1] + notas[2] + notas[3] + notas[4]

	// Precisa ter certeza que o len esta na mesma definição do array então é feito essa formatação
	// O length pega a quantidade de posiçoes dentro do array
	fmt.Println(len(notas))

	media := soma / float64(len(notas))

	fmt.Print("Media de notas ", media)
}
