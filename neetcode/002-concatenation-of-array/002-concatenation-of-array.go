package neetcode

// getConcatenation
//
// You are given an integer array nums of length n. Create an array
// ans of length 2n where ans[i] == nums[i] and ans[i + n] == nums[i]
// for 0 <= i < n (0-indexed).
func getConcatenation(nums []int) []int {
	oldSize := len(nums)

	twice := make([]int, 2*oldSize)

	copy(twice[:oldSize], nums)
	copy(twice[oldSize:], nums)

	return twice
}
