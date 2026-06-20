package solver

import (
	"fmt"
	"math"
	"slae-solver/io"
	"slae-solver/model"
)

type GaussSolver struct{}

func NewGaussSolver() *GaussSolver {
	return &GaussSolver{}
}

func (s *GaussSolver) Solve(originalMatrix *model.Matrix) *model.SolutionResult {
	matrix := originalMatrix.Copy()
	n := matrix.Size

	io.PrintHeader("Метод Гаусса с выбором ведущего элемента")
	io.PrintInfo("Исходная матрица:")
	io.PrintMatrix(matrix)

	for k := 0; k < n; k++ {
		maxRow := k
		for i := k + 1; i < n; i++ {
			if math.Abs(matrix.Get(i, k)) > math.Abs(matrix.Get(maxRow, k)) {
				maxRow = i
			}
		}

		if maxRow != k {
			io.PrintStep(k, fmt.Sprintf("Меняем местами строку %d и %d", k, maxRow))
			matrix.SwapRows(k, maxRow)
		}

		for i := k + 1; i < n; i++ {
			factor := matrix.Get(i, k) / matrix.Get(k, k)
			matrix.SetB(i, matrix.GetB(i)-factor*matrix.GetB(k))
			for j := k; j < n; j++ {
				matrix.Set(i, j, matrix.Get(i, j)-factor*matrix.Get(k, j))
			}
		}

		io.PrintStep(k, "Промежуточная матрица:")
		io.PrintMatrix(matrix)
		io.Pause()
	}

	x := make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		sum := 0.0
		for j := i + 1; j < n; j++ {
			sum += matrix.Get(i, j) * x[j]
		}
		x[i] = (matrix.GetB(i) - sum) / matrix.Get(i, i)
	}

	io.PrintSuccess("Решение методом Гаусса найдено.")
	io.PrintDivider()

	return model.NewSolutionResult(x, 1)
}
