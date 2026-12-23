package main

import "fmt"

func isValidSudoku(board [][]byte) bool {
	// row check
	for i:=0; i<9;i++ {
		var seen [9]bool
		for j:=0; j<9; j++ {
			if board[i][j] == '.' {
				continue
			}
			d := board[i][j] - '1'
			if seen[d] {
				return false
			}
			seen[d] = true
		}
	}

	// col check
	for j:=0; j<9;j++ {
		var seen [9]bool
		for i:=0; i<9; i++ {
			if board[i][j] == '.' {
				continue
			}
			d := board[i][j] - '1'
			if seen[d] {
				return false
			}
			seen[d] = true
		}
	}

	boxStartRow := []int{0,3,6}
	boxStartCol := []int{0,3,6}
	// grid check
	for _, gridStartRow := range boxStartRow{
		for _, gridStartCol := range boxStartCol{
			var seen [9]bool
			for i:=gridStartRow; i<gridStartRow+3; i++ {
				for j:=gridStartCol; j<gridStartCol+3; j++ {
					if board[i][j] == '.' {
						continue
					}
					d := board[i][j] - '1'
					if seen[d] {
						return false
					}
					seen[d] = true
				}
			}
		}
	}

	return true
}

func isValidSudokuOnePass(board [][]byte) bool {
	var rows [9][9]bool	// [row_index, sudooku_value] = seen_earlier_or_not
	var cols [9][9]bool
	var boxes [9][9]bool

	for i:=0; i<9; i++ {
		for j:=0; j<9; j++ {
			if board[i][j] == '.' {
				continue
			}
			d := board[i][j] - '1'
			if rows[i][d] || cols[j][d] || boxes[i/3 * 3 + j/3][d]{
				return false
			}
			rows[i][d] = true
			cols[j][d] = true
			boxes[i/3 * 3 + j/3][d] = true
		}
	}
	return true
}
func main() {
	board := [][]byte{{'5', '3', '.', '.', '7', '.', '.', '.', '.'}, {'6', '.', '.', '1', '9', '5', '.', '.', '.'}, {'.', '9', '8', '.', '.', '.', '.', '6', '.'}, {'8', '.', '.', '.', '6', '.', '.', '.', '3'}, {'4', '.', '.', '8', '.', '3', '.', '.', '1'}, {'7', '.', '.', '.', '2', '.', '.', '.', '6'}, {'.', '6', '.', '.', '.', '.', '2', '8', '.'}, {'.', '.', '.', '4', '1', '9', '.', '.', '5'}, {'.', '.', '.', '.', '8', '.', '.', '7', '9'}}
	fmt.Println(isValidSudoku(board))
	fmt.Println(isValidSudokuOnePass(board))
}