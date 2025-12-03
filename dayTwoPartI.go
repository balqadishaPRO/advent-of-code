package main

import (
	"fmt"
	"os"
)

func findNumOfDigits(number int) int {
	count := 0
	for number > 0 {
		number /= 10
		count++
	}

	return count
}

func parseNumberOne(number int) int {
	count := findNumOfDigits(number)
	if count%2 != 0 {
		return -1
	}

	count /= 2
	for count > 0 {
		number /= 10
		count--
	}
	return number
}

func parseNumberTwo(number int) int {
	count := findNumOfDigits(number)
	if count%2 != 0 {
		return -1
	}

	pow := power(1, count/2)
	temp := number % pow
	return temp
}

func power(number, pow int) int {
	for pow > 0 {
		number *= 10
		pow--
	}

	return number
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
