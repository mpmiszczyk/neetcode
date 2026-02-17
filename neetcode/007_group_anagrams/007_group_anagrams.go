// Package neetcode
package neetcode

import (
	"maps"
)

type letterCounts map[rune]int

func groupAnagrams(words []string) [][]string {
	firstWord := words[0]

	counts := []letterCounts{countLetters(firstWord)}
	grouppedWords := [][]string{{firstWord}}

	for _, word := range words[1:] {
		count := countLetters(word)

		for w, words := range grouppedWords {
			if maps.Equal(count, counts[w]) {
				grouppedWords[w] = append(words, word)
				break
			} else if w == len(grouppedWords)-1 {
				// did not match with the last words group
				// create a new group, just with this word
				counts = append(counts, count)
				grouppedWords = append(grouppedWords, []string{word})
			}
		}
	}

	return grouppedWords
}

func countLetters(word string) letterCounts {
	count := letterCounts{}
	for _, letter := range word {
		count[letter] = count[letter] + 1
	}

	return count
}
