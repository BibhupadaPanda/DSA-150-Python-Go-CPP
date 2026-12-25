package main

import "fmt"

func maximum_subarray(nums []int) int {
	max_sum, current_sum := nums[0], nums[0]
	for i := 1; i < len(nums); i++ {
		current_sum = max(nums[i], current_sum+nums[i])
		max_sum = max(max_sum, current_sum)
	}
	return max_sum
}

func main() {
	nums := []int{-2, 1, -3, 4, -1, 2, 1, -5, 4} // Output: 6
	fmt.Println(maximum_subarray(nums))
	nums = []int{-5, -2, -8, -1, -4}
	fmt.Println(maximum_subarray(nums)) // Output: -1
}
