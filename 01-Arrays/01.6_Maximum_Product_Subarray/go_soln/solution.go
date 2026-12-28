package main

import (
	"fmt"
	"math"
)

func max(a, b, c int) int {
	if a > b {
		if a > c {
			return a
		}
		return c
	}
	if b > c {
		return b
	}
	return c
}
func min(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}
func maxProduct(nums []int) int {

	if len(nums) == 0 {
		return 0
	}
	max_product := nums[0]
	min_product := nums[0]
	result := float64(nums[0])

	for i := 1; i < len(nums); i++ {
		temp_max := max_product
		max_product = max(nums[i], max_product*nums[i], min_product*nums[i])
		min_product = min(nums[i], temp_max*nums[i], min_product*nums[i])
		result = math.Max(float64(result), float64(max_product))
	}
	return int(result)
}

func main() {
	nums := []int{-2, 0, -1}
	fmt.Println(maxProduct(nums))
	nums = []int{2, 3, -2, 4}
	fmt.Println(maxProduct(nums))
}
