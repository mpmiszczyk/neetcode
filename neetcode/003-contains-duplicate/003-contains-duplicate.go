// Package neetcode
package neetcode

type Present struct{}

func hasDuplicate(nums []int) bool {
	seen := make(map[int]Present)
	var alreadySeen bool

	for _, n := range nums {
		_, alreadySeen = seen[n]
		if alreadySeen {
			return true
		} else {
			seen[n] = Present{}
		}
	}

	return false
}
