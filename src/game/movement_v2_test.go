package game

import (
	"testing"
)

func TestShiftRightV2(t *testing.T) {
	testCases := []TestCellCmp{
		{
			name:                   "shift single cell at rightest position to right",
			expectedNumOfMovements: 0,
			expectedCells:          []Cell{Cell{}, Cell{}, Cell{}, Cell{val: 2, isRendered: true}},
			actualCells:            []Cell{Cell{}, Cell{}, Cell{}, Cell{val: 2, isRendered: true}},
		},
		{
			name:                   "shift cell right",
			expectedNumOfMovements: 1,
			expectedCells:          []Cell{Cell{}, Cell{}, Cell{val: 2, isRendered: true}, Cell{val: 2, isRendered: true}},
			actualCells:            []Cell{Cell{val: 2, isRendered: true}, Cell{}, Cell{}, Cell{val: 2, isRendered: true}},
		},
		{
			name:                   "shift multiple in tandem cells to right",
			expectedNumOfMovements: 2,
			expectedCells:          []Cell{Cell{}, Cell{}, Cell{val: 2, isRendered: true}, Cell{val: 2, isRendered: true}},
			actualCells:            []Cell{Cell{val: 2, isRendered: true}, Cell{val: 2, isRendered: true}, Cell{}, Cell{}},
		},
		{
			name:                   "shift multiple cells to right",
			expectedNumOfMovements: 2,
			expectedCells:          []Cell{Cell{}, Cell{}, Cell{val: 2, isRendered: true}, Cell{val: 2, isRendered: true}},
			actualCells:            []Cell{Cell{val: 2, isRendered: true}, Cell{}, Cell{val: 2, isRendered: true}, Cell{}},
		},
		{
			name:                   "shift when all cells exists to right",
			expectedNumOfMovements: 0,
			expectedCells:          []Cell{Cell{val: 2, isRendered: true}, Cell{val: 2, isRendered: true}, Cell{val: 2, isRendered: true}, Cell{val: 2, isRendered: true}},
			actualCells:            []Cell{Cell{val: 2, isRendered: true}, Cell{val: 2, isRendered: true}, Cell{val: 2, isRendered: true}, Cell{val: 2, isRendered: true}},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.SkipNow()
			actualNumOfMovements, _ := ShiftRightV2(tc.actualCells)
			t.Skip(actualNumOfMovements)
			// compareCells(t, tc, actualNumOfMovements)
		})
	}
}
