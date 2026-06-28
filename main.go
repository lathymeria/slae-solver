package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"time"

	"slae-solver/analyzer"
	"slae-solver/io"
	"slae-solver/model"
	"slae-solver/solver"
)

func main() {
	var filePath string
	var randomSize int
	var stepByStep bool
	var maxIter int
	var zss int

	flag.StringVar(&filePath, "f", "", "Путь к файлу (.txt, .csv, .json)")
	flag.StringVar(&filePath, "file", "", "Путь к файлу")
	flag.IntVar(&randomSize, "r", 0, "Сгенерировать случайную матрицу размера N")
	flag.IntVar(&randomSize, "random", 0, "Сгенерировать случайную матрицу")
	flag.BoolVar(&stepByStep, "s", false, "Пошаговый вывод (паузы)")
	flag.BoolVar(&stepByStep, "step", false, "Пошаговый вывод (паузы)")

	flag.IntVar(&maxIter, "max-iter", 1000, "Максимальное количество итераций для метода Зейделя")
	flag.IntVar(&zss, "zss", 20, "Число итераций метода Зейделя, после которых начнется тихий счет (0 - выводить все)")

	flag.Parse()

	if maxIter <= 0 {
		fmt.Println("Ошибка: максимальное количество шагов (-max-iter) должно быть больше 0.")
		os.Exit(1)
	}
	if zss < 0 {
		zss = 0
	}

	if filePath == "" && randomSize == 0 {
		fmt.Println("Использование: slae-solver [опции]")
		flag.PrintDefaults()
		os.Exit(1)
	}

	io.SetStepByStep(stepByStep)

	var matrix *model.Matrix
	var err error

	if filePath != "" {
		matrix, err = io.ReadFromFile(filePath)
		if err != nil {
			io.PrintWarning("Ошибка инициализации матрицы: " + err.Error())
			os.Exit(1)
		}
	} else if randomSize > 0 {
		matrix = generateRandomMatrix(randomSize)
	}

	io.PrintHeader("Тестирование алгоритмов")

	gauss := solver.NewGaussSolver()
	lu := solver.NewLUSolver()

	seidel := solver.NewSeidelSolver(maxIter, zss)

	results := []struct {
		Name   string
		Result *model.SolutionResult
	}{
		{"Метод Гаусса", gauss.Solve(matrix)},
		{"LU-разложение", lu.Solve(matrix)},
		{"Метод Зейделя", seidel.Solve(matrix)},
	}

	analyzer.PrintComparisonTable(results, matrix)
}

func generateRandomMatrix(n int) *model.Matrix {
	rand.New(rand.NewSource(time.Now().UnixNano()))
	A := make([][]float64, n)
	b := make([]float64, n)

	for i := 0; i < n; i++ {
		A[i] = make([]float64, n)
		sum := 0.0
		for j := 0; j < n; j++ {
			if i != j {
				A[i][j] = rand.Float64() * 10
				sum += A[i][j]
			}
		}
		A[i][i] = sum + rand.Float64()*10 + 1
		b[i] = rand.Float64() * 100
	}

	return model.NewMatrix(A, b)
}
