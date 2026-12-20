package main

import (
	"fmt"
	"time"
)

func main() {
	// AUTOMATIC ENTRY:
	start := time.Now()
	board, err := collect_puzzle("https://www.puzzle-pipes.com/")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// MANUAL ENTRY:
	// task := "9ddcaaaaaaaa2222"
	// parsed, _ := parse_task(task)
	// board := Board{pipes: parsed, width: 4, height: 4}

	solve(board)
	fmt.Println("total elapsed time:", time.Since(start))
}
