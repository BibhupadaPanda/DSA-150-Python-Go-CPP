package main

import "fmt"

func product_exchange_delf(nums []int) []int {
	prefix, suffix := 1, 1
	n := len(nums)
	ans := make([]int, n)
	for i := 0; i < n; i++ {
		ans[i] = prefix
		prefix *= nums[i]
	}
	for i := n - 1; i >= 0; i-- {
		ans[i] *= suffix
		suffix *= nums[i]
	}
	return ans

}

func main() {
	nums := []int{1, 2, 3, 4}
	fmt.Println(product_exchange_delf(nums)) // Output: [24, 12, 8, 6]
	nums = []int{-1, 1, 0, -3, 3}
	fmt.Println(product_exchange_delf(nums)) // Output: [0, 0, 9, 0, 0]
}
