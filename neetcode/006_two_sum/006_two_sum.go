// Package neetcode
package neetcode

// Given an array of integers nums and an integer target, return the
// indices i and j such that nums[i] + nums[j] == target and i != j.

// You may assume that every input has exactly one pair of indices i
// and j that satisfy the condition.

// Return the answer with the smaller index first.

func twoSum(nums []int, target int) []int {
	indexesOfCheckedNumbers := make(map[int]int, len(nums))

	for i, num := range nums {
		lookingFor := target - num

		if foundIndex, found := indexesOfCheckedNumbers[lookingFor]; found {
			return []int{foundIndex, i}
		} else {
			if _, loverIndexFound := indexesOfCheckedNumbers[num]; !loverIndexFound {
				indexesOfCheckedNumbers[num] = i
			}
		}
	}
	return []int{}
}
