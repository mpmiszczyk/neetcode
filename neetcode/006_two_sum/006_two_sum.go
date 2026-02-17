// Package neetcode
package neetcode

import "fmt"

// Given an array of integers nums and an integer target, return the
// indices i and j such that nums[i] + nums[j] == target and i != j.

// You may assume that every input has exactly one pair of indices i
// and j that satisfy the condition.

// Return the answer with the smaller index first.

func twoSum(nums []int, target int) []int {
	indexes := make(map[int][]int, len(nums))

	for i, num := range nums {
		indexes[num] = append(indexes[num], i)
	}

	fmt.Println("indexes", indexes)

	for i, first := range nums {
		lookingFor := target - first
		for _, j := range indexes[lookingFor] {
			if j > i {
				return []int{i, j}
			}
		}
	}

	return []int{}
}
