package main

import (
	"errors"
	"fmt"
	"time"
)

func solve(board Board) {
	start := time.Now()
	printBoard(board)
	fmt.Println("solving elapsed time:", time.Since(start))
}

func isSolved(board Board) bool {
	for i := 0; i < board.width; i++ {
		for j := 0; j < board.height; j++ {
			valid, _ := board.checkValid(i, j)
			if !valid {
				return false
			}
		}
	}
	return true
}

func printBoard(board Board) {
	fmt.Println("board size is", board.width, board.height)
	for i := 0; i < board.height; i++ {
		for j := 0; j < board.width; j++ {
			value := board.get(i, j)
			fmt.Printf("%04b ", value)
		}
		fmt.Printf("\n")
	}
	for i := 0; i < board.height; i++ {
		for j := 0; j < board.width; j++ {
			valid, _ := board.checkValid(i, j)
			if valid {
				fmt.Printf("Y ")
			} else {
				fmt.Printf("X ")
			}
		}
		fmt.Printf("\n")
	}
	fmt.Println("isSolved:", isSolved(board))
}

type Board struct {
	// pipes could contain a trailing nibble, if width * height % 2 != 0
	// the nibble is structured as bottom, left, top, right
	// from most significant to least significant bit
	pipes  PackedPipes
	width  int
	height int
}

// If outside board, returns NULL_PIPE
func (board Board) get(row int, col int) Pipe {
	if row >= board.height || col >= board.width || row < 0 || col < 0 {
		return NULL_PIPE
	}
	return board.pipes.get(row*board.width + col)
}

func (board Board) rotate(row int, col int, numRotations int) error {
	pipe := board.get(row, col)
	if pipe == NULL_PIPE {
		return errors.New("index out of bounds")
	}
	pipe = (pipe << numRotations) | (pipe >> (-numRotations & 0xF))
	return nil
}

func (board Board) checkValid(row int, col int) (bool, error) {
	if row >= board.height || col >= board.width || row < 0 || col < 0 {
		return false, errors.New("outside of board")
	}
	currPipe := board.get(row, col)
	// TODO: figure out if cast is the right action here
	if row == board.height-1 && (currPipe.getValueFromDirection(Bottom)) {
		return false, nil
	}
	if col == 0 && (currPipe.getValueFromDirection(Left)) {
		return false, nil
	}
	if row == 0 && (currPipe.getValueFromDirection(Top)) {
		return false, nil
	}
	if col == board.width-1 && (currPipe.getValueFromDirection(Right)) {
		return false, nil
	}
	bottom := board.get(row+1, col)
	if (currPipe.getValueFromDirection(Bottom)) != (bottom.getValueFromDirection(Top)) {
		return false, nil
	}
	left := board.get(row, col-1)
	if (currPipe.getValueFromDirection(Left)) != (left.getValueFromDirection(Right)) {
		return false, nil
	}
	right := board.get(row, col+1)
	if (currPipe.getValueFromDirection(Right)) != (right.getValueFromDirection(Left)) {
		return false, nil
	}
	top := board.get(row-1, col)
	if (currPipe.getValueFromDirection(Top)) != (top.getValueFromDirection(Bottom)) {
		return false, nil
	}
	return true, nil
}

func (board Board) checkValidInOneDirection(pipe Pipe, direction PipeDirection) {

}
