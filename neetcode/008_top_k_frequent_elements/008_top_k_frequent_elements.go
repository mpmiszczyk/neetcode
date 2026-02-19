// Package neetcode
package neetcode

import "fmt"

/*
Given an integer array nums and an integer k, return the k most
frequent elements within the array.

The test cases are generated such that the answer is always unique.

You may return the output in any order.
*/

func topKFrequent(nums []int, k int) []int {
	frequencies := map[int]int{}

	for _, n := range nums {
		frequencies[n] = frequencies[n] + 1
	}

	fmt.Println("frequencies", frequencies)

	topNumbers := make([]int, k)
	topCounts := make([]int, k)

	for number, count := range frequencies {
		for i := range k {
			if count > topCounts[i] {
				topNumbers = insert(topNumbers, number, i)
				topCounts = insert(topCounts, count, i)
				break
			}
		}
	}

	return topNumbers
}

func insert(slice []int, value int, index int) []int {
	return append(slice[:index], append([]int{value}, slice[index:(len(slice)-1)]...)...)
}
