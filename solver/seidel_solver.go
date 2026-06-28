package solver

import (
	"fmt"
	"math"
	"slae-solver/io"
	"slae-solver/model"
)

const epsilon = 1e-5

type SeidelSolver struct {
	MaxIterations int
	SilentLimit   int
}

func NewSeidelSolver(maxIter, silentLimit int) *SeidelSolver {
	return &SeidelSolver{
		MaxIterations: maxIter,
		SilentLimit:   silentLimit,
	}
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

	for iterations < s.MaxIterations {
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

		shouldPrint := s.SilentLimit == 0 || iterations <= s.SilentLimit || iterations == s.MaxIterations

		if s.SilentLimit > 0 && iterations == s.SilentLimit+1 {
			io.PrintInfo("Шагов слишком много для вывода в консоль! Остальные шаги будут посчитаны про себя. Для того, чтобы вывести шаги полностью, запустите с опцией -zss 0 (подробнее в --help).")
		}

		if shouldPrint {
			io.PrintStep(iterations, fmt.Sprintf("x = %v", xNew))

			if s.SilentLimit == 0 || iterations <= s.SilentLimit {
				io.Pause()
			}
		}

		isDivergent := false
		for i := 0; i < n; i++ {
			if math.IsNaN(xNew[i]) || math.IsInf(xNew[i], 0) {
				isDivergent = true
				break
			}
		}

		if isDivergent {
			if !shouldPrint {

				io.PrintStep(iterations, fmt.Sprintf("x = %v", xNew))
			}
			io.PrintWarning(fmt.Sprintf("Метод расходится (значения достигли бесконечности/NaN). Остановка на шаге %d.", iterations))
			io.PrintDivider()
			return model.NewSolutionResult(xNew, iterations)
		}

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

	if s.SilentLimit > 0 && iterations > s.SilentLimit && iterations < s.MaxIterations {
		io.PrintStep(iterations, fmt.Sprintf("x = %v", xNew))
	}

	if iterations == s.MaxIterations {
		io.PrintWarning("Достигнуто максимальное число итераций. Сходимость не гарантируется.")
	} else {
		io.PrintSuccess(fmt.Sprintf("Решение найдено за %d итераций.", iterations))
	}
	io.PrintDivider()

	return model.NewSolutionResult(xNew, iterations)
}
