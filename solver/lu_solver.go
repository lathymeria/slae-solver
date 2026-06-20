package solver

import (
	"slae-solver/io"
	"slae-solver/model"
)

type LUSolver struct{}

func NewLUSolver() *LUSolver {
	return &LUSolver{}
}

func (s *LUSolver) Solve(originalMatrix *model.Matrix) *model.SolutionResult {
	matrix := originalMatrix.Copy()
	n := matrix.Size

	L := make([][]float64, n)
	U := make([][]float64, n)
	for i := 0; i < n; i++ {
		L[i] = make([]float64, n)
		U[i] = make([]float64, n)
	}

	io.PrintHeader("LU-разложение")

	for i := 0; i < n; i++ {
		for k := i; k < n; k++ {
			sum := 0.0
			for j := 0; j < i; j++ {
				sum += L[i][j] * U[j][k]
			}
			U[i][k] = matrix.Get(i, k) - sum
		}

		for k := i; k < n; k++ {
			if i == k {
				L[i][i] = 1.0
			} else {
				sum := 0.0
				for j := 0; j < i; j++ {
					sum += L[k][j] * U[j][i]
				}
				L[k][i] = (matrix.Get(k, i) - sum) / U[i][i]
			}
		}

		io.PrintStep(i, "Матрицы L и U обновлены:")
		io.PrintRawMatrix("L", L)
		io.PrintRawMatrix("U", U)
		io.Pause()
	}

	y := make([]float64, n)
	for i := 0; i < n; i++ {
		sum := 0.0
		for j := 0; j < i; j++ {
			sum += L[i][j] * y[j]
		}
		y[i] = matrix.GetB(i) - sum
	}

	x := make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		sum := 0.0
		for j := i + 1; j < n; j++ {
			sum += U[i][j] * x[j]
		}
		x[i] = (y[i] - sum) / U[i][i]
	}

	io.PrintVector("Вектор y", y)
	io.PrintSuccess("Решение через LU-разложение найдено.")
	io.PrintDivider()

	return model.NewSolutionResult(x, 1)
}
