// Package neetcode
package neetcode

import "fmt"

// Given an array of integers nums and an integer target, return the
// indices i and j such that nums[i] + nums[j] == target and i != j.

// You may assume that every input has exactly one pair of indices i
// and j that satisfy the condition.

// Return the answer with the smaller index first.

func twoSum(nums []int, target int) []int {
	limitFirst := len(nums) - 1

	for i, first := range nums[:limitFirst] {
		for j, second := range nums[i+1:] {
			if first+second == target {
				return []int{i, i + j + 1}
			}
		}
	}

	return []int{}
}
