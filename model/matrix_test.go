package model

import (
	"testing"
)

func TestIsDiagonallyDominant(t *testing.T) {

	validMatrix := NewMatrix([][]float64{
		{10, 2, 1},
		{1, 5, 1},
		{2, 3, 10},
	}, []float64{1, 1, 1})

	if !validMatrix.IsDiagonallyDominant() {
		t.Error("Ожидалось: матрица обладает диагональным преобладанием")
	}

	invalidMatrix := NewMatrix([][]float64{
		{1, 10, 1},
		{10, 1, 1},
		{2, 3, 10},
	}, []float64{1, 1, 1})

	if invalidMatrix.IsDiagonallyDominant() {
		t.Error("Ожидалось: матрица НЕ обладает диагональным преобладанием")
	}
}

func TestSwapRows(t *testing.T) {
	m := NewMatrix([][]float64{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}, []float64{10, 20, 30})

	m.SwapRows(0, 2)

	if m.Get(0, 0) != 7 || m.GetB(0) != 30 {
		t.Errorf("Строки не поменялись местами корректно. Ожидалось a[0][0]=7, b[0]=30")
	}
}
