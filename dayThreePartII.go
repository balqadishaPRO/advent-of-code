package main

import (
	"bufio"
	"fmt"
	"os"
)

func deleteThreeNumbers(nums string) int {
	remove := len(nums) - 12
	if remove <= 0 {
		num := 0
		limit := len(nums)
		if limit > 12 {
			limit = 12
		}
		for i := 0; i < limit; i++ {
			num = num*10 + int(nums[i]-'0')
		}
		return num
	}

	stack := make([]int, 0, len(nums))
	for i := 0; i < len(nums); i++ {
		d := int(nums[i] - '0')
		for remove > 0 && len(stack) > 0 && stack[len(stack)-1] < d {
			stack = stack[:len(stack)-1]
			remove--
		}
		stack = append(stack, d)
	}
	if remove > 0 {
		if remove >= len(stack) {
			stack = stack[:0]
		} else {
			stack = stack[:len(stack)-remove]
		}
	}

	num := 0
	for i := 0; i < 12 && i < len(stack); i++ {
		num = num*10 + stack[i]
	}
	return num
}

func main() {
	content, err := os.Open("dayThreeInput.txt")
	//content, err := os.Open("sample.txt")
	if err != nil {
		fmt.Printf("Could not open file: ", err)
	}
	defer content.Close()

	scanner := bufio.NewScanner(content)

	ans := 0
	for scanner.Scan() {
		line := scanner.Text()
		numbers := deleteThreeNumbers(line)
		ans += numbers
		fmt.Println(numbers, "\n", "********************", "\n")
	}
	fmt.Println("The joltage is: ", ans)

}
