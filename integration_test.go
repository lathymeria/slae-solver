package main

import (
	"math"
	"os"
	"testing"

	"slae-solver/analyzer"
	"slae-solver/io"
	"slae-solver/solver"
)

func TestFullPipelineConvergent(t *testing.T) {
	content := "10 1 1 12\n2 10 1 13\n2 2 10 14\n"
	tmpFile := "test_matrix.txt"
	os.WriteFile(tmpFile, []byte(content), 0644)
	defer os.Remove(tmpFile)

	matrix, err := io.ReadFromFile(tmpFile)
	if err != nil {
		t.Fatalf("Ошибка чтения файла: %v", err)
	}

	seidel := solver.NewSeidelSolver(1000, 20)
	result := seidel.Solve(matrix)

	residual := analyzer.CalculateResidual(matrix, result.Roots)
	maxResidual := analyzer.CalculateMaxResidual(residual)

	if maxResidual > 1e-4 {
		t.Errorf("Интеграционный тест провален: слишком большая невязка %e", maxResidual)
	}
}

func TestDivergentMatrix(t *testing.T) {
	content := "1 10 11\n10 1 11\n"
	tmpFile := "test_divergent.txt"
	os.WriteFile(tmpFile, []byte(content), 0644)
	defer os.Remove(tmpFile)

	matrix, _ := io.ReadFromFile(tmpFile)

	seidel := solver.NewSeidelSolver(1000, 0)
	result := seidel.Solve(matrix)

	residual := analyzer.CalculateResidual(matrix, result.Roots)
	maxResidual := analyzer.CalculateMaxResidual(residual)

	if !math.IsNaN(maxResidual) && maxResidual < 1.0 {
		t.Errorf("Ожидалась огромная невязка при расходимости, получено: %f", maxResidual)
	}
}
