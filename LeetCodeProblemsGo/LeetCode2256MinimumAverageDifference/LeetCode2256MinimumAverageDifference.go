package LeetCode2256MinimumAverageDifference

import (
	"fmt"
	"math"
)

func minimumAverageDifference(nums []int) int {
	length := len(nums)
	prefixSum := make([]int, length)
	sum := nums[0]
	for i := 1; i < length; i++ {
		sum += nums[i]
		prefixSum[i] = prefixSum[i-1] + nums[i-1]
	}
	preAvg := 0
	postAvg := 0
	delta := 0
	minDelta := math.MaxInt
	minIndex := 0
	for i := 0; i < length; i++ {
		preAvg = prefixSum[i] + nums[i]
		preAvg /= i + 1
		postAvg = 0
		if length-i-1 != 0 {
			postAvg = sum - prefixSum[i] - nums[i]
			postAvg /= length - i - 1
		}
		delta = int(math.Abs(float64(preAvg) - float64(postAvg)))
		if delta < minDelta {
			minDelta = delta
			minIndex = i
		}
	}
	return minIndex
}

func Calculate() {
	nums := []int{2, 5, 3, 9, 5, 3}
	fmt.Println(minimumAverageDifference(nums))
}
