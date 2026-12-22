package LeetCode3545MinimumDeletionsForAtMostKDistinctCharacters

import (
	"slices"
)

func minDeletion(s string, k int) int {
	var length int = int('z' - 'a' + 1)
	if k >= length {
		return 0
	}
	freq := make([]int, length)
	for _, c := range s {
		freq[int(c-'a')]++
	}
	slices.Sort(freq)
	counter := 0
	for i := 0; i < length-k; i++ {
		counter += freq[i]
	}
	return counter

}
