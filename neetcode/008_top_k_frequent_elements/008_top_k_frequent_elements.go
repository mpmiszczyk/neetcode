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
	topFrequency := 0
	frequencies := map[int]int{}

	for _, n := range nums {
		frequencies[n] = frequencies[n] + 1
		if frequencies[n] > topFrequency {
			topFrequency = frequencies[n]
		}
	}

	fmt.Println("frequencies", frequencies)

	frequencyIndex := make([][]int, topFrequency+1)

	for number, count := range frequencies {
		fmt.Println("number", number, "count", count, "frequencyIndex", frequencyIndex)
		frequencyIndex[count] = append(frequencyIndex[count], number)
	}

	topNumbers := []int{}

	for i := len(frequencyIndex) - 1; i >= 0; i-- {
		if len(frequencyIndex[i]) != 0 {
			topNumbers = append(topNumbers, frequencyIndex[i]...)
		}

		if len(topNumbers) >= k {
			break
		}
	}

	return topNumbers[:k]
}

func insert(slice []int, value int, index int) []int {
	return append(slice[:index], append([]int{value}, slice[index:(len(slice)-1)]...)...)
}
