package main

import (
	"fmt"
	"os"
)

func repetition(number int) []int {
	count := findNumOfDigits(number)

}

func main() {
	content, err := os.ReadFile("dayTwoInput.txt")
	if err != nil {
		fmt.Printf("Could not open file: ", err)
		return
	}

	cur := 0
	var first int
	var second int
	sum := 0

	for i := 0; i < len(content); i++ {
		if content[i] == '-' {
			first = cur
			fmt.Println("The first number is: ", first)
			cur = 0
		} else if content[i] == ',' {
			second = cur
			for n := first; n <= second; n++ {
				x := parseNumberOne(n)
				y := parseNumberTwo(n)
				if x == y && x != -1 {
					sum += n
				}
			}

			first = 0
			second = 0
			cur = 0
		} else {
			cur = cur*10 + int(content[i]) - '0'
		}
	}

	fmt.Println("The number is: ", sum)
}
