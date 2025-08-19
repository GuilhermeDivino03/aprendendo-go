package main

import "fmt"

func main() {
	// Criando um mapo com nome do aluno como chave e a nota como valor
	estudantes := map[string]float64{
		"Pedro": 10,
		"Ana":   5.5,
		"Julia": 7.9,
		"Alex":  4.8,
	}

	fmt.Println(estudantes)

	for nome, nota := range estudantes {
		status := "Reprovado"

		if nota >= 6.0 {
			status = "Aprovado"
		}

		fmt.Printf("Aluno: %s | nota: %.2f | status: %s\n", nome, nota, status)
	}
}
