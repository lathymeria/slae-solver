package model

import "math"

type Matrix struct {
	Data [][]float64
	B    []float64
	Size int
}

func NewMatrix(data [][]float64, b []float64) *Matrix {
	return &Matrix{
		Data: data,
		B:    b,
		Size: len(data),
	}
}

func (m *Matrix) Copy() *Matrix {
	newData := make([][]float64, m.Size)
	newB := make([]float64, m.Size)
	for i := range m.Data {
		newData[i] = make([]float64, m.Size)
		copy(newData[i], m.Data[i])
	}
	copy(newB, m.B)
	return NewMatrix(newData, newB)
}

func (m *Matrix) SwapRows(row1, row2 int) {
	if row1 == row2 {
		return
	}
	m.Data[row1], m.Data[row2] = m.Data[row2], m.Data[row1]
	m.B[row1], m.B[row2] = m.B[row2], m.B[row1]
}

func (m *Matrix) IsDiagonallyDominant() bool {
	for i := 0; i < m.Size; i++ {
		sum := 0.0
		for j := 0; j < m.Size; j++ {
			if i != j {
				sum += math.Abs(m.Data[i][j])
			}
		}
		if math.Abs(m.Data[i][i]) < sum {
			return false
		}
	}
	return true
}

func (m *Matrix) Get(row, col int) float64 {
	return m.Data[row][col]
}

func (m *Matrix) Set(row, col int, value float64) {
	m.Data[row][col] = value
}

func (m *Matrix) GetB(row int) float64 {
	return m.B[row]
}

func (m *Matrix) SetB(row int, value float64) {
	m.B[row] = value
}
