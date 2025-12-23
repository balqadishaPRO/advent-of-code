package main

import (
	"bufio"
	"fmt"
	"os"
)

func takingTwoNumbers(nums string) int {
	first, ind, backup := 0, 0, 0
	for i := 0; i < len(nums); i++ {
		if int(nums[i]-'0') > first {
			backup = first
			first = int(nums[i] - '0')
			ind = i
			fmt.Println("The number is: ", first, "   The index is: ", ind)
			fmt.Println("The backup is: ", backup, "\n")
		}
	}

	ind++
	second := 0
	if ind+1 >= len(nums) {
		second = first
		first = backup
		fmt.Println("index is too big")
	} else {
		fmt.Println("searching second number")
		for i := ind; i < len(nums); i++ {
			if second < int(nums[i]-'0') {
				second = int(nums[i] - '0')
			}
		}
	}

	fmt.Println("-----------------")

	return first*10 + second
}

func main() {
	//content, err := os.Open("dayThreeInput.txt")
	content, err := os.Open("sample.txt")
	if err != nil {
		fmt.Printf("Could not open file: ", err)
	}
	defer content.Close()

	scanner := bufio.NewScanner(content)

	ans := 0
	for scanner.Scan() {
		line := scanner.Text()
		numbers := takingTwoNumbers(line)
		ans += numbers
		fmt.Println(numbers, "\n", "********************", "\n")
	}
	fmt.Println("The joltage is: ", ans)

}
