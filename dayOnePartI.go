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

		fmt.Printf("The char is: %c\n", line[0])
		fmt.Println("The number is: ", number)

		number %= 100

		if line[0] == 'R' {
			dial += number
		} else {
			dial -= number
		}

		if dial < 0 {
			dial += 100
		} else if dial > 99 {
			dial -= 100
		}

		if dial == 0 {
			count++
		}

		fmt.Println("<----The dial is: ", dial)
	}

	fmt.Printf("The count is: %d", count)
}
