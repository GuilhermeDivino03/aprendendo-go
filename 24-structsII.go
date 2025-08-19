package main

import (
	"fmt"
	"strings"
)

// Definindo uma struct
type Pessoa struct {
	Nome     string
	Idade    int
	Endereco string
}

func main() {
	pessoa1 := Pessoa{
		Nome:     "Guilherme",
		Idade:    21,
		Endereco: "Rua torta, 121",
	}

	pessoa2 := Pessoa{
		Nome:     "Nataly",
		Idade:    21,
		Endereco: "Rua torta, 121",
	}

	linha := "-"

	fmt.Println("Informaçoes da pessoa")
	fmt.Printf("Nome: %s\n", pessoa1.Nome)
	fmt.Printf("Idade: %d\n", pessoa1.Idade)
	fmt.Printf("Endereco: %s\n", pessoa1.Endereco)

	fmt.Println(strings.Repeat(linha, 50))

	fmt.Printf("Nome: %s\n", pessoa2.Nome)
	fmt.Printf("Idade: %d\n", pessoa2.Idade)
	fmt.Printf("Endereco: %s\n", pessoa2.Endereco)

}
