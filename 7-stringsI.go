package main

import (
	"fmt"
	"strings"
)

func main() {
	nomeDoFilme := "Velozes e furiosos"
	nomeDoFilme2 := "velozes e furiosos"

	// Go é uma linguagem case sensitive
	fmt.Println(nomeDoFilme == nomeDoFilme2)

	/*
		Importando o package strings da para manipular quantas vezes você quer que uma variavel se repita, por exemplo abaixo
		foi declarado uma variavel onde é definido uma linha que logo abaixo é pedida para ser impressa 30 vezes, onde é controlado a quantidade de vezes que ela aparece na tela.

		Obrigatoriamente necessario ser string
	*/
	linha := "-"

	fmt.Println(strings.Repeat(linha, 30))

	// Strings multi-linha
	descricaoDoFilme := `
		Desta maneira
		pode-se organizar os textos
		da maneira que acha mais adequada
		tendo uma maior facilidade.
	`

	fmt.Println(descricaoDoFilme)

	// Verifica se uma palavra existe dentro de uma string
	fmt.Println("Contem a palavra: ", strings.Contains(descricaoDoFilme, "facilidade"))

}
