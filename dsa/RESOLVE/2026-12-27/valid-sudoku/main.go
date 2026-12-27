package main

import "fmt"

// LC 36: https://leetcode.com/problems/valid-sudoku/

func isValidSudoku(board [][]byte) bool {
	// rows := make([][]bool, 9)
	// cols := make([][]bool, 9)
	// box := make([][]bool, 9)
	var rows, cols, box [9][9]bool

	isValid := true
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			if board[i][j] == '.' {
				continue
			}

			cell := board[i][j] - '1'

			// if rows[i] == nil {
			// 	rows[i] = make([]bool, 9)
			// }

			// if cols[j] == nil {
			// 	cols[j] = make([]bool, 9)
			// }

			// if box[i/3 * 3 + j/3] == nil {
			// 	box[i/3 * 3 + j/3] = make([]bool, 9)
			// }

			if rows[i][cell] || cols[j][cell] || box[i/3*3+j/3][cell] {
				isValid = false
				break
			}

			rows[i][cell], cols[j][cell], box[i/3*3+j/3][cell] = true, true, true
		}

		if !isValid {
			break
		}
	}
	return isValid
}

func main() {
	board := [][]byte{{'5', '3', '.', '.', '7', '.', '.', '.', '.'}, {'6', '.', '.', '1', '9', '5', '.', '.', '.'}, {'.', '9', '8', '.', '.', '.', '.', '6', '.'}, {'8', '.', '.', '.', '6', '.', '.', '.', '3'}, {'4', '.', '.', '8', '.', '3', '.', '.', '1'}, {'7', '.', '.', '.', '2', '.', '.', '.', '6'}, {'.', '6', '.', '.', '.', '.', '2', '8', '.'}, {'.', '.', '.', '4', '1', '9', '.', '.', '5'}, {'.', '.', '.', '.', '8', '.', '.', '7', '9'}}
	fmt.Println(isValidSudoku(board))
}
