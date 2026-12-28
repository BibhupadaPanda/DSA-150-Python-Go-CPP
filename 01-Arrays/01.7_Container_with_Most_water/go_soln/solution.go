package main

import "fmt"

func ContainerWithMostWater(height []int) int {
	left, right := 0, len(height)-1
	maxArea := 0
	for left < right {
		width := right - left
		currentHeight := 0
		if height[left] < height[right] {
			currentHeight = height[left]
			left++
		} else {
			currentHeight = height[right]
			right--
		}
		currentArea := width * currentHeight
		if currentArea > maxArea {
			maxArea = currentArea
		}
	}
	return maxArea
}

func main() {
	height := []int{1, 8, 6, 2, 5, 4, 8, 3, 7}
	fmt.Println(ContainerWithMostWater(height))
	height = []int{1, 1}
	fmt.Println(ContainerWithMostWater(height))
	height = []int{4, 3, 2, 1, 4}
	fmt.Println(ContainerWithMostWater(height))
	height = []int{1, 2, 1}
	fmt.Println(ContainerWithMostWater(height))
}
