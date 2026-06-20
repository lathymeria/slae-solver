package solver

import "slae-solver/model"

type SlaeSolver interface {
	Solve(matrix *model.Matrix) *model.SolutionResult
}
