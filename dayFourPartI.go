package main

import (
	"bufio"
	"fmt"
	"os"
)

func possibleRolls(text [][]byte) int {
	out := 0
	offsets := [8][2]int{
		{-1, 0}, {-1, -1}, {0, -1}, {1, 0},
		{1, 1}, {0, 1}, {-1, 1}, {1, -1},
	}

	rows := len(text)
	for r := 0; r < rows; r++ {
		for c := 0; c < len(text[r]); c++ {
			if text[r][c] != '@' {
				continue
			}
			count := 0
			for _, off := range offsets {
				nr := r + off[0]
				nc := c + off[1]
				if nr >= 0 && nr < rows && nc >= 0 && nc < len(text[nr]) {
					if text[nr][nc] == '@' {
						count++
					}
				}
			}
			if count < 4 {
				out++
			}
		}
	}
	return out
}

func main() {
	f, err := os.Open("dayFourInput.txt")
	if err != nil {
		fmt.Printf("Could not open file: %v\n", err)
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	var text [][]byte

	for scanner.Scan() {
		line := scanner.Text()
		text = append(text, []byte(line))
	}
	if err := scanner.Err(); err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		return
	}

	ans := possibleRolls(text)
	fmt.Println("All the possible rolls:", ans)
}
