package io

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"slae-solver/model"
)

type SlaeConfig struct {
	Matrix  [][]float64 `json:"matrix"`
	VectorB []float64   `json:"vector_b"`
}

func ReadFromFile(filePath string) (*model.Matrix, error) {
	if strings.HasSuffix(filePath, ".txt") || strings.HasSuffix(filePath, ".csv") {
		delimiter := " "
		if strings.HasSuffix(filePath, ".csv") {
			delimiter = ","
		}
		return readTxtOrCsv(filePath, delimiter)
	} else if strings.HasSuffix(filePath, ".json") {
		return readJson(filePath)
	}
	return nil, errors.New("неподдерживаемый формат файла")
}

func readTxtOrCsv(filePath, delimiter string) (*model.Matrix, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {

		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("указанный файл '%s' не найден", filePath)
		}

		return nil, err
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	var validLines []string
	for _, line := range lines {
		if strings.TrimSpace(line) != "" {
			validLines = append(validLines, line)
		}
	}

	n := len(validLines)
	A := make([][]float64, n)
	b := make([]float64, n)

	for i, line := range validLines {
		parts := strings.Fields(strings.ReplaceAll(line, delimiter, " "))
		if len(parts) != n+1 {
			return nil, errors.New("ошибка формата строки")
		}
		A[i] = make([]float64, n)
		for j := 0; j < n; j++ {
			val, _ := strconv.ParseFloat(parts[j], 64)
			A[i][j] = val
		}
		val, _ := strconv.ParseFloat(parts[n], 64)
		b[i] = val
	}

	return model.NewMatrix(A, b), nil
}

func readJson(filePath string) (*model.Matrix, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {

		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("указанный файл '%s' не найден", filePath)
		}
		return nil, err
	}

	var config SlaeConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return model.NewMatrix(config.Matrix, config.VectorB), nil
}
