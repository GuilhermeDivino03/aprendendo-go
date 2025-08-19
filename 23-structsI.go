package main

import "fmt"

// Definindo uma struct
type Carro struct {
	Modelo string
	Ano    int
	cor    string
}

func main() {
	carro1 := Carro{
		Modelo: "Golf",
		Ano:    2015,
		cor:    "preto",
	}
	fmt.Println("Informaçoes do carro")
	fmt.Printf("Modelo: %s\n", carro1.Modelo)
	fmt.Printf("Ano: %d\n", carro1.Ano)
	fmt.Printf("Cor: %s\n", carro1.cor)
}
