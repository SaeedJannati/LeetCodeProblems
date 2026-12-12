package LeetCode3732MaximumProductOfThreeElementsAfterOneReplacement

import (
	"fmt"
	"math"
)

func maxProduct(nums []int) int64 {
	largest, secondLargest := 0, 0
	current := 0
	for _, num := range nums {
		current = int(math.Abs(float64(num)))
		if current > largest {
			secondLargest = largest
			largest = current
			continue
		}
		if current > secondLargest {
			secondLargest = current
			continue
		}
	}
	var result int64 = int64(largest)
	result *= int64(secondLargest)
	result *= 1e5
	return result

}
func Calculate() {
	nums := []int{-5, 7, 0}
	fmt.Println(maxProduct(nums))
}
