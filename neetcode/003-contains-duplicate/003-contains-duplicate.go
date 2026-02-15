package neetcode

import (
	"fmt"
	"slices"
)

func hasDuplicate(nums []int) bool {
	slices.Sort(nums)

	fmt.Println(nums)

	for i := range len(nums) - 1 {
		if nums[i] == nums[i+1] {
			return true
		}
	}

	return false
}
