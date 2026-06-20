package analyzer

import (
	"fmt"
	"math"
	"strings"

	"slae-solver/model"
)

func CalculateResidual(matrix *model.Matrix, roots []float64) []float64 {
	n := matrix.Size
	residual := make([]float64, n)

	for i := 0; i < n; i++ {
		ax := 0.0
		for j := 0; j < n; j++ {
			ax += matrix.Get(i, j) * roots[j]
		}
		residual[i] = math.Abs(ax - matrix.GetB(i))
	}

	return residual
}

func CalculateMaxResidual(residual []float64) float64 {
	max := 0.0
	for _, v := range residual {
		if math.IsNaN(v) {
			return math.NaN()
		}
		if v > max {
			max = v
		}
	}
	return max
}

func PrintComparisonTable(results []struct {
	Name   string
	Result *model.SolutionResult
}, originalMatrix *model.Matrix) {
	fmt.Println("\n=== Сводная таблица результатов ===")
	fmt.Printf("%-30s | %-15s | %-20s\n", "Метод", "Число итераций", "Макс. невязка")
	fmt.Println(strings.Repeat("-", 73))

	for _, entry := range results {
		residual := CalculateResidual(originalMatrix, entry.Result.Roots)
		maxResidual := CalculateMaxResidual(residual)
		fmt.Printf("%-30s | %-15d | %.5e\n", entry.Name, entry.Result.Iterations, maxResidual)
	}

	fmt.Println(strings.Repeat("-", 73))
}
