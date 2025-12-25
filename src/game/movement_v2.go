package game

import (
	"fmt"
	"log/slog"
)

// Movement v2 basically aims to does everything in movement.go but animated

// Moves cells for a given direction
func MoveV2(g *Game, d Direction) [][]Cell {

	newCells := g.board.cells

	totalNumOfMovements := 0
	totalMergeScore := 0
	slog.Info(fmt.Sprintf("Move event with dir %s", GetDirectionName(d)))
	switch d {
	case RIGHT:

		for _, row := range g.board.cells {
			ShiftRightV2(row)

			mergeScore, err := MergeSlice(row, len(row)-1)

			if err == nil && mergeScore > 0 {
				totalMergeScore += mergeScore
				ShiftRightV2(row)
			}
		}
	case LEFT:
		for _, row := range g.board.cells {
			totalNumOfMovements += ShiftLeft(row)
			mergeScore, err := MergeSlice(row, 0)

			if err == nil && mergeScore > 0 {
				totalMergeScore += mergeScore
				ShiftLeft(row)
			}
		}
	case UP:
		row_s := len(g.board.cells)
		if row_s < 1 {
			break
		}

		col_s := len(g.board.cells[0])

		for j := range col_s {
			v_slice, err := TakeVerticalSlice(g.board.cells, j)

			if err == nil {
				totalNumOfMovements += ShiftUp(v_slice)
				mergeScore, err := MergeSliceRef(v_slice, 0)

				if err == nil && mergeScore > 0 {
					totalMergeScore += mergeScore
					ShiftUp(v_slice)
				}
			}
		}
	case DOWN:
		row_s := len(g.board.cells)
		if row_s < 1 {
			break
		}

		col_s := len(g.board.cells[0])

		for j := range col_s {
			v_slice, err := TakeVerticalSlice(g.board.cells, j)

			if err == nil {
				totalNumOfMovements += ShiftDown(v_slice)
				mergeScore, err := MergeSliceRef(v_slice, len(v_slice)-1)

				if err == nil && mergeScore > 0 {
					totalMergeScore += mergeScore
					ShiftDown(v_slice)
				}
			}
		}
	}

	return newCells

}

func ShiftRightV2(row []Cell) ([]Cell, []MoveAnimation) {
	numOfMovements := 0
	size := len(row)
	empties := make([]bool, len(row))
	newRow := row
	moveAnimations := make([]MoveAnimation, 0)

	for i := size - 1; i >= 0; i-- {
		cell := &newRow[i]
		if !cell.isRendered {
			empties[i] = true
		} else {
			right_empty, err := FirstEmptyFrom(empties, size-1)
			if err == nil && right_empty > i {

				cell_to := &newRow[right_empty]
				moveAnimations = append(moveAnimations, *CreateMoveAnimation(*cell, *cell_to, Vec2{cell_to.pos_x, cell_to.pos_y}, MOVE_CELL_ANIMATION_DURATION, true, cell.val))

				cell.val = 0
				cell.isRendered = false

				ChangeCellState(cell, cell_to)
				empties[right_empty] = false
				empties[i] = true
				numOfMovements++
			}
		}
	}

	return newRow, moveAnimations
}
