package main

import "fmt"

func contains_duplicate(nums []int) bool {
	// create a hashmap to store the numbers with value true if already seen
	seen := make(map[int]bool)

	for i := 0; i < len(nums); i++ {
		// check if the number is already in the hashmap
		if seen[nums[i]] == true {
			return true // if found, return true
		}
		// if not found, add the current number to the hashmap with value true
		seen[nums[i]] = true
	}
	return false

}

func main() {
	nums := []int{1, 2, 3, 4, 5}
	fmt.Println(contains_duplicate(nums)) // Output: false

	nums = []int{1, 2, 3, 4, 5, 1}
	fmt.Println(contains_duplicate(nums)) // Output: true
}
