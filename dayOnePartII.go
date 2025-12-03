package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	content, err := os.Open("dayOneInput.txt")
	if err != nil {
		fmt.Printf("Could not open file:\n", err)
		return
	}
	defer content.Close()

	scanner := bufio.NewScanner(content)

	dial := 50
	count := 0

	for scanner.Scan() {
		line := scanner.Text()

		number := 0
		for i := 1; i < len(line); i++ {
			number = number*10 + int(line[i]-'0')
		}

		full := number / 100
		rem := number % 100
		count += full

		start := dial

		if line[0] == 'R' {
			if rem > 0 && start != 0 && rem >= 100-start {
				count++
			}
			dial = (start + rem) % 100
		} else {
			if rem > 0 && start != 0 && rem >= start {
				count++
			}
			dial = (start - rem + 100) % 100
		}

		//if dial == 0 && !flag {
		//	count++
		//}

		fmt.Println("<----The dial is: ", dial)
	}

	fmt.Printf("The count is: %d", count)
}
