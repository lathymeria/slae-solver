package model

type SolutionResult struct {
	Roots      []float64
	Iterations int
}

func NewSolutionResult(roots []float64, iterations int) *SolutionResult {
	return &SolutionResult{
		Roots:      roots,
		Iterations: iterations,
	}
}
