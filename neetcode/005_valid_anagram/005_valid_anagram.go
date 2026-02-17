// Package neetcode
package neetcode

func isAnagram(s string, t string) bool {
	letterCounts := map[rune]int{}

	for _, letter := range s {
		letterCounts[letter] = letterCounts[letter] + 1
	}

	for _, letter := range t {
		letterCounts[letter] = letterCounts[letter] - 1
	}

	for _, count := range letterCounts {
		if count != 0 {
			return false
		}
	}

	return true
}
