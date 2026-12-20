package main

import (
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// func collect_puzzle(url string) (board Board, err error) {
// 	start := time.Now()
// 	c := colly.NewCollector(colly.MaxDepth(0), colly.MaxBodySize(0))
// 	c.OnRequest(func(r *colly.Request) {
// 		fmt.Println("Visiting", r.URL)
// 	})
// 	var task string
// 	var puzzle_width int
// 	var puzzle_height int
// 	c.OnHTML("#rel script", func(e *colly.HTMLElement) {
// 		if e.Index != 0 {
// 			return
// 		}
// 		// parse task from javascript
// 		task = extract_from_text(e.Text, "task = '", "'")
// 		var err error
// 		puzzle_width, err = strconv.Atoi(extract_from_text(e.Text, "puzzleWidth: ", ","))
// 		if err != nil {
// 			fmt.Println("Error:", err)
// 			return
// 		}
// 		puzzle_height, err = strconv.Atoi(extract_from_text(e.Text, "puzzleHeight: ", " ,"))
// 		if err != nil {
// 			fmt.Println("Error:", err)
// 			return
// 		}
// 	})
// 	c.Visit(url)
// 	packed_pipes, err := parse_task(task)
// 	if err != nil {
// 		return Board{}, err
// 	}
// 	fmt.Println("scrape and parse elapsed time:", time.Since(start))
// 	return Board{pipes: packed_pipes, width: puzzle_width, height: puzzle_height}, nil
// }

func collect_puzzle(url string) (board Board, err error) {
	fetchStart := time.Now()
	res, err := http.Get(url)
	if err != nil {
		return Board{}, err
	}
	rawBody, err := io.ReadAll(res.Body)
	if err != nil {
		return Board{}, err
	}
	fmt.Println("fetch elapsed time:", time.Since(fetchStart))
	parseStart := time.Now()
	body := string(rawBody)
	task := extract_from_text(body, "task = '", "'")
	pipes, err := parse_task(task)
	if err != nil {
		return Board{}, err
	}
	width, err := strconv.Atoi(extract_from_text(body, `"w" value="`, `"`))
	if err != nil {
		return Board{}, err
	}
	height, err := strconv.Atoi(extract_from_text(body, `"h" value="`, `"`))
	if err != nil {
		return Board{}, err
	}
	fmt.Println("parse elapsed time:", time.Since(parseStart))
	return Board{pipes, width, height}, nil
}

// Extract some substring, excluding start and end
func extract_from_text(str string, start string, end string) string {
	start_index := strings.Index(str, start)
	str = str[start_index+len(start):]
	end_index := strings.Index(str, end)
	return str[:end_index]
}

func parse_task(task string) (PackedPipes, error) {
	// hex.DecodeString expects an even length hex string.
	// since the encoding is per nibble, it could be odd, so pad.
	extra_nibble := len(task)%2 != 0
	if extra_nibble {
		task += "0"
	}
	task_bytes, err := hex.DecodeString(task)
	if err != nil {
		return nil, err
	}
	return PackedPipes(task_bytes), nil
}
