package piscine

import "github.com/01-edu/z01"

func EightQueens() {
	var board [8]int

	var safe func([8]int, int, int) bool
	safe = func(board [8]int, col, row int) bool {
		for c := 0; c < col; c++ {
			if board[c] == row || board[c]-c == row-col || board[c]+c == row+col {
				return false
			}
		}
		return true
	}

	var solve func([8]int, int)
	solve = func(board [8]int, col int) {
		if col == 8 {
			for i := 0; i < 8; i++ {
				z01.PrintRune(rune(board[i] + '1'))
			}
			z01.PrintRune('\n')
			return
		}
		for row := 0; row < 8; row++ {
			if safe(board, col, row) {
				board[col] = row
				solve(board, col+1)
			}
		}
	}

	solve(board, 0)
}
