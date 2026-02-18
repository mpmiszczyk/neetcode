// Package neetcode
package neetcode

const caracters = 26

type letterCounts [caracters]int

func groupAnagrams(words []string) [][]string {
	sameCounts := map[letterCounts][]string{}

	for _, word := range words {
		count := countLetters(word)

		sameCounts[count] = append(sameCounts[count], word)
	}

	listOfWords := [][]string{}

	for _, words := range sameCounts {
		listOfWords = append(listOfWords, words)
	}

	return listOfWords
}

func countLetters(word string) letterCounts {
	count := letterCounts{}
	for _, letter := range word {
		letterIndex := letter - 'a'
		count[letterIndex]++
	}

	return count
}
