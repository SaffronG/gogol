package main

import (
	"fmt"
	"sync"
)

func ModWrap(index, length int) int {
	return (index%length + length) % length
}

func ForRange(start, end int, action func(int)) {
	for i := start; i < end; i++ {
		action(i)
	}
}

func Repeat(count int, action func()) {
	ForRange(0, count, func(_ int) {
		action()
	})
}

func ForRange2d(rowsStart, rowsEnd, columnsStart, columnsEnd int, action func(int, int)) {
	ForRange(rowsStart, rowsEnd, func(row int) {
		ForRange(columnsStart, columnsEnd, func(column int) {
			action(row, column)
		})
	})
}

func AddJob(group *sync.WaitGroup, job func()) {
	group.Add(1)
	go func() {
		defer group.Done()
		job()
	}()
}

func ForRangeParallel(group *sync.WaitGroup, start, end int, action func(int)) {
	ForRange(start, end, func(i int) {
		AddJob(group, func() {
			action(i)
		})
	})
}

func ForRange2dParallel(
	group *sync.WaitGroup, rowsStart, rowEnd, columnStart, columnEnd int, action func(int, int),
) {
	ForRange2d(rowsStart, rowEnd, columnStart, columnEnd, func(row, column int) {
		AddJob(group, func() {
			action(row, column)
		})
	})
}

type Board [][]bool

func NewBoard(rows, cols int) Board {
	b := make(Board, rows)
	ForRange(0, rows, func(r int) {
		b[r] = make([]bool, cols)
	})
	return b
}

func CountNeighbors(prev Board, r, c int) int {
	rows := len(prev)
	cols := len(prev[0])

	count := 0

	ForRange(-1, 2, func(dr int) {
		ForRange(-1, 2, func(dc int) {
			if dr == 0 && dc == 0 {
				return
			}
			rr := ModWrap(r+dr, rows)
			cc := ModWrap(c+dc, cols)
			if prev[rr][cc] {
				count++
			}
		})
	})

	return count
}

func StepRegion(prev, curr, next Board, rowStart, rowEnd, colStart, colEnd int) {
	ForRange2d(rowStart, rowEnd, colStart, colEnd, func(r, c int) {
		n := CountNeighbors(prev, r, c)

		if curr[r][c] {
			next[r][c] = (n == 2 || n == 3)
		} else {
			next[r][c] = (n == 3)
		}
	})
}

func Step(prev, curr, next Board, parallel bool) {
	rows := len(curr)
	cols := len(curr[0])

	if !parallel {
		StepRegion(prev, curr, next, 0, rows, 0, cols)
		return
	}

	var wg sync.WaitGroup

	// parallelize by row
	ForRangeParallel(&wg, 0, rows, func(r int) {
		StepRegion(prev, curr, next, r, r+1, 0, cols)
	})

	wg.Wait()
}

func Rotate(prev, curr, next *Board) {
	*prev, *curr, *next = *curr, *next, *prev
}

func PrintAlive(board Board) {
	rows := len(board)
	cols := len(board[0])

	fmt.Println("Alive cells:")
	ForRange2d(0, rows, 0, cols, func(r, c int) {
		if board[r][c] {
			fmt.Printf("(%d,%d)\n", r, c)
		}
	})
}

func main() {
	rows, cols := 40, 40

	prev := NewBoard(rows, cols)
	curr := NewBoard(rows, cols)
	next := NewBoard(rows, cols)

	// glider
	curr[1][2] = true
	curr[2][3] = true
	curr[3][1] = true
	curr[3][2] = true
	curr[3][3] = true

	fmt.Println("Initial:")
	PrintAlive(curr)

	Repeat(500, func() {
		Step(prev, curr, next, true) // toggle parallel here
		Rotate(&prev, &curr, &next)
	})

	fmt.Println("\nFinal:")
	PrintAlive(curr)
}
