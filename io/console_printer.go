package io

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"slae-solver/model"
)

const (
	reset = "\033[0m"
	bold  = "\033[1m"
	dim   = "\033[2m"
)

var stepByStep bool

func SetStepByStep(enable bool) {
	stepByStep = enable
}

func Pause() {
	if stepByStep {
		fmt.Print(dim + "  [Нажмите Enter для продолжения...]" + reset)
		bufio.NewReader(os.Stdin).ReadBytes('\n')
	}
}

func PrintHeader(title string) {
	fmt.Println()
	fmt.Println(bold + "- " + title + " -" + reset)
}

func PrintStep(step int, description string) {
	fmt.Printf("%s[Шаг %d] %s%s\n", dim, step, reset, description)
}

func PrintInfo(message string) {
	fmt.Printf(" > %s\n", message)
}

func PrintWarning(message string) {
	fmt.Printf("%s[Внимание!]%s %s\n", bold, reset, message)
}

func PrintSuccess(message string) {
	fmt.Printf("%s[Успех!]%s %s\n", bold, reset, message)
}

func PrintMatrix(matrix *model.Matrix) {
	n := matrix.Size
	for i := 0; i < n; i++ {
		fmt.Print("  | ")
		for j := 0; j < n; j++ {
			fmt.Printf("%8.3f ", matrix.Get(i, j))
		}
		fmt.Print("| ")
		fmt.Printf("%8.3f\n", matrix.GetB(i))
	}
	fmt.Println()
}

func PrintRawMatrix(name string, matrix [][]float64) {
	fmt.Printf("  Матрица %s:\n", name)
	n := len(matrix)
	for i := 0; i < n; i++ {
		fmt.Print("  | ")
		for j := 0; j < n; j++ {
			fmt.Printf("%8.3f ", matrix[i][j])
		}
		fmt.Println("|")
	}
	fmt.Println()
}

func PrintVector(name string, vector []float64) {
	fmt.Printf("  %s = [", name)
	for i, val := range vector {
		fmt.Printf("%8.5f", val)
		if i < len(vector)-1 {
			fmt.Print(", ")
		}
	}
	fmt.Println("]")
}

func PrintDivider() {
	fmt.Println(strings.Repeat("-", 60))
}
