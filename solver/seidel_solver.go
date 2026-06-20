package solver

import (
	"fmt"
	"math"
	"slae-solver/io"
	"slae-solver/model"
)

const (
	epsilon             = 1e-5
	maxIterations       = 100
	divergenceThreshold = 1e10
)

type SeidelSolver struct{}

func NewSeidelSolver() *SeidelSolver {
	return &SeidelSolver{}
}

func (s *SeidelSolver) Solve(matrix *model.Matrix) *model.SolutionResult {
	n := matrix.Size
	x := make([]float64, n)
	xNew := make([]float64, n)
	iterations := 0

	io.PrintHeader("Итерационный метод Зейделя")
	if !matrix.IsDiagonallyDominant() {
		io.PrintWarning("Матрица не обладает строгим диагональным преобладанием!")
	}

	for iterations < maxIterations {
		for i := 0; i < n; i++ {
			sum1 := 0.0
			sum2 := 0.0

			for j := 0; j < i; j++ {
				sum1 += matrix.Get(i, j) * xNew[j]
			}
			for j := i + 1; j < n; j++ {
				sum2 += matrix.Get(i, j) * x[j]
			}

			xNew[i] = (matrix.GetB(i) - sum1 - sum2) / matrix.Get(i, i)
		}

		iterations++

		isDivergent := false
		for i := 0; i < n; i++ {
			if math.IsNaN(xNew[i]) || math.IsInf(xNew[i], 0) || math.Abs(xNew[i]) > divergenceThreshold {
				isDivergent = true
				break
			}
		}

		if isDivergent {
			io.PrintWarning(fmt.Sprintf("Метод расходится (значения > 1e10). Остановка на шаге %d.", iterations))
			io.PrintDivider()
			return model.NewSolutionResult(xNew, iterations)
		}

		io.PrintStep(iterations, fmt.Sprintf("x = %v", xNew))
		io.Pause()

		converge := true
		for i := 0; i < n; i++ {
			diff := math.Abs(xNew[i] - x[i])
			if math.IsNaN(diff) || diff > epsilon {
				converge = false
				break
			}
		}

		if converge {
			break
		}
		copy(x, xNew)
	}

	if iterations == maxIterations {
		io.PrintWarning("Достигнуто максимальное число итераций. Сходимость не гарантируется.")
	} else {
		io.PrintSuccess(fmt.Sprintf("Решение найдено за %d итераций.", iterations))
	}
	io.PrintDivider()

	return model.NewSolutionResult(xNew, iterations)
}
