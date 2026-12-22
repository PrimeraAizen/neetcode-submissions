import "fmt"

func isValidSudoku(board [][]byte) bool {
	// 1. Итерация по row

	for i := 0; i < len(board); i++ {
		row := make(map[byte]struct{})
		for j := 0; j < len(board[i]); j++ {
			if board[i][j] == '.' {
				continue
			}
			if _, ok := row[board[i][j]]; ok {
				return false
			} else {
				row[board[i][j]] = struct{}{}
			}
		}
	}

	// 2. Итерация по column
	for i := 0; i < len(board); i++ {
		col := make(map[byte]struct{})
		for j := 0; j < len(board[i]); j++ {
			if board[j][i] == '.' {
				continue
			}
			if _, ok := col[board[j][i]]; ok {
				return false
			} else {
				col[board[j][i]] = struct{}{}
			}
		}
	}


	boxes := make([][]byte, 9)
	for i := 0; i < len(board); i++ {
		for j := 0; j < len(board); j++ {
			box_index := (i / 3) * 3 + (j / 3)
			boxes[box_index] = append(boxes[box_index], board[i][j])
		}
	}

	for i := range boxes {
		sq := make(map[byte]struct{})
		for j := range boxes {
			if boxes[i][j] == '.' {
				continue
			}
			if _, ok := sq[boxes[i][j]]; ok {
				return false
			} else {
				sq[boxes[i][j]] = struct{}{}
			}
		}
	}

	return true
}
