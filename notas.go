package main

import (
	"fmt"
	"sort"
)

const (
	mediaAprovacao  = 7.0
	mediaProvaFinal = 5.0
)

// Aluno representa um estudante com seu nome e notas.
type Aluno struct {
	Nome  string
	Notas []float64
}

// CalcularMedia calcula e retorna a média das notas do aluno.
func (a Aluno) CalcularMedia() float64 {
	if len(a.Notas) == 0 {
		return 0.0
	}
	soma := 0.0
	for _, nota := range a.Notas {
		soma += nota
	}
	return soma / float64(len(a.Notas))
}

// Situacao retorna a situação do aluno (APROVADO, RECUPERAÇÃO, REPROVADO).
func (a Aluno) Situacao() string {
	media := a.CalcularMedia()
	if media >= mediaAprovacao {
		return "APROVADO"
	} else if media >= mediaProvaFinal {
		return "RECUPERAÇÃO"
	}
	return "REPROVADO"
}

func main() {
	// Criar uma lista (slice) de Alunos para representar a turma.
	turma := []Aluno{
		{Nome: "João", Notas: []float64{7.5, 8.0, 9.5}},
		{Nome: "Maria", Notas: []float64{9.0, 9.5, 10.0}},
		{Nome: "Pedro", Notas: []float64{6.0, 7.0, 6.5}},
		{Nome: "Ana", Notas: []float64{8.5, 8.0, 7.5}},
	}

	// Exibir informações de cada aluno
	fmt.Println("=== BOLETIM DOS ALUNOS ===\n")

	// Ordenar nomes dos alunos alfabeticamente
	sort.Slice(turma, func(i, j int) bool {
		return turma[i].Nome < turma[j].Nome
	})

	// Variáveis para cálculo da média geral
	somaTodasAsNotas := 0.0
	totalNotas := 0

	for _, aluno := range turma {
		fmt.Printf("Aluno: %s\n", aluno.Nome)
		fmt.Printf("Notas: %v\n", aluno.Notas)
		fmt.Printf("Média: %.2f\n", aluno.CalcularMedia())
		fmt.Printf("Situação: %s\n", aluno.Situacao())
		fmt.Println()

		// Acumular para média geral
		for _, nota := range aluno.Notas {
			somaTodasAsNotas += nota
			totalNotas++
		}
	}

	// Calcular e exibir média geral da turma
	mediaGeral := somaTodasAsNotas / float64(totalNotas)
	fmt.Println("=== ESTATÍSTICAS DA TURMA ===")
	fmt.Printf("Total de Alunos: %d\n", len(turma))
	fmt.Printf("Total de Notas: %d\n", totalNotas)
	fmt.Printf("Média Geral da Turma: %.2f\n", mediaGeral)
}
