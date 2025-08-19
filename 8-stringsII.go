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
	// Convertendo textos para maiusculo
	fmt.Println(strings.ToUpper(descricaoDoFilme))

	fmt.Println(strings.Repeat(linha, 50))

	// Convertendo textos para minusculo
	fmt.Println(strings.ToLower(descricaoDoFilme))

	fmt.Println(strings.Repeat(linha, 50))

	// Convertendo para deixar a primeira letra  de cada palavra em maiusculo
	fmt.Println(strings.Title(descricaoDoFilme))

	fmt.Println(strings.Repeat(linha, 50))

	// Encontrar a posição de um caractere
	fmt.Println(strings.Index(descricaoDoFilme, "a"))

	fmt.Println(strings.Repeat(linha, 50))

	//Contando o numero de ocorrencias de um caractere
	fmt.Println(strings.Count(descricaoDoFilme, "a"))

	fmt.Println(strings.Repeat(linha, 50))

	// Substituir palavras por outras com replaceAll substitui tudo e com apenas o replace substitui uma vez apenas
	fmt.Println(strings.ReplaceAll(descricaoDoFilme, "maneira", "forma"))

	fmt.Println(strings.Replace(descricaoDoFilme, "maneira", "forma", 3))
}
