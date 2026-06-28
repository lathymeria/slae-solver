package solver

import (
	"math"
	"testing"

	"slae-solver/model"
)

func getStandardTestMatrix() *model.Matrix {
	A := [][]float64{
		{10, 1, 1},
		{2, 10, 1},
		{2, 2, 10},
	}
	b := []float64{12, 13, 14}
	return model.NewMatrix(A, b)
}

func checkRoots(t *testing.T, roots []float64, expected []float64, methodName string) {
	for i := range roots {
		if math.Abs(roots[i]-expected[i]) > 1e-4 {
			t.Errorf("[%s] Корень x[%d] = %f, ожидалось %f", methodName, i, roots[i], expected[i])
		}
	}
}

func TestGaussSolver(t *testing.T) {
	matrix := getStandardTestMatrix()
	solver := NewGaussSolver()
	result := solver.Solve(matrix)
	checkRoots(t, result.Roots, []float64{1, 1, 1}, "Gauss")
}

func TestLUSolver(t *testing.T) {
	matrix := getStandardTestMatrix()
	solver := NewLUSolver()
	result := solver.Solve(matrix)
	checkRoots(t, result.Roots, []float64{1, 1, 1}, "LU")
}

func TestSeidelSolver(t *testing.T) {
	matrix := getStandardTestMatrix()

	solver := NewSeidelSolver(1000, 20)
	result := solver.Solve(matrix)
	checkRoots(t, result.Roots, []float64{1, 1, 1}, "Seidel")
}
