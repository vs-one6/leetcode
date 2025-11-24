package main

import "fmt"

func maxAreaBruteForce(heights []int) int {

	max_area := 0
	n := len(heights)
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			length := min(heights[i], heights[j])
			width := j - i
			area := length * width
			max_area = max(max_area, area)
		}
	}
	return max_area
}
func maxAreaOptimalSolution(heights []int) int {
	max_area := 0
	n := len(heights)
	l := 0
	r := n - 1
	for l < r {
		h := (min(heights[l], heights[r]))
		max_area = int(max(max_area, h*(r-l)))
		if heights[l] < heights[r] {
			l++
		} else {
			r--
		}

	}
	return max_area
}
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func problem() {
	heights := []int{5, 9, 2, 4}
	fmt.Println("the max area using brute force technique O(n^2)", maxAreaBruteForce(heights))
	fmt.Println("the max area using optimal technique O(n)", maxAreaOptimalSolution(heights))
}
