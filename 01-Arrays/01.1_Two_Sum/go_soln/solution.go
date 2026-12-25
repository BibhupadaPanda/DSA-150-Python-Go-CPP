package main

import "fmt"

func twoSum(nums []int, target int) []int {
	// Create a hashmap to store the numbers and their indices already seen.
	seen := make(map[int]int)

	for i, num := range nums {
		// Calculate the complement of the current number.
		complement := target - num

		//check if the complement is already in the hashmap
		if index, exists := seen[complement]; exists {
			//if found, return the indices of the two numbers
			return []int{index, i}
		}
		//if not found, add the current number and its index to the hashmap
		seen[nums[i]] = i
	}
	return []int{} // return empty slice if no solution is found
}

func main() {
	nums := []int{2, 7, 11, 15}
	target := 9
	result := twoSum(nums, target) // Call the twoSum function

	//since the function returns an empty slice if no solution is found, we can check the length of the result to determine if a solution was found
	if len(result) == 0 {
		fmt.Println("No solution found")
	} else {
		fmt.Printf("Indices of the two numbers that add up to %d are: %v\n", target, result)
	}
}
