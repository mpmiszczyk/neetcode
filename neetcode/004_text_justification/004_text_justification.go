// Package neetcode
package neetcode

import (
	"fmt"
	"strings"
)

func fullJustify(words []string, maxWidth int) []string {
	var wordsByLine [][]string
	line := 0

	wordsInLine := []string{words[0]}
	lineLength := len(words[0])

	for i, word := range words[1:] {
		fmt.Println("calculated line lenght", wordsInLine, word, lineLength, len(word), lineLength+1+len(word))

		if lineLength+len(word)+1 <= maxWidth {
			fmt.Println(">>> adding word", word)
			lineLength += 1 + len(word)
			wordsInLine = append(wordsInLine, word)
		} else {
			fmt.Println(">>> adding new line", word)
			wordsByLine = append(wordsByLine, wordsInLine)
			line++
			lineLength = len(word)
			wordsInLine = []string{word}
		}

		if i == len(words[1:]) {
			fmt.Println(">>>adding last line")
			wordsByLine = append(wordsByLine, wordsInLine)
		}
	}

	fmt.Println("wordsByLine", len(wordsByLine), wordsByLine)

	lines := make([]string, len(wordsByLine))

	for i, line := range wordsByLine {
		if singleWord(line) || lastLine(i, wordsByLine) {
			fmt.Println("last line", i, line)
			lines[i] = leftAdjust(line, maxWidth)
		} else {
			fmt.Println("adjusting", i, line)
			lines[i] = widthAdjust(line, maxWidth)
		}
	}

	fmt.Printf("!!! lines(%v): %v\n", len(wordsByLine), wordsByLine)
	return lines
}

func singleWord(line []string) bool {
	return len(line) == 1
}

func lastLine(current int, all [][]string) bool {
	return current == len(all)
}

func widthAdjust(words []string, maxWidth int) string {
	var lengthOfwords int
	for _, word := range words {
		lengthOfwords += len(word)
	}
	gapsToFill := maxWidth - lengthOfwords
	numberOfGaps := len(words) - 1

	shortGapLength := gapsToFill / numberOfGaps
	longGapLength := shortGapLength + 1

	longGapsCount := gapsToFill % numberOfGaps
	// shortGapCount := gapsToFill - longGapLength

	wordsWithShortGaps := strings.Join(words[longGapsCount:], gap(shortGapLength))

	var line string
	if longGapsCount != 0 {
		wordsWithLongGaps := strings.Join(words[:longGapsCount], gap(longGapLength))
		fmt.Println("wordsWithLongGaps", longGapsCount, longGapLength, wordsWithLongGaps)

		line = strings.Join([]string{wordsWithLongGaps, wordsWithShortGaps}, gap(shortGapLength))
	} else {
		line = wordsWithShortGaps
	}

	// line := ""
	// for _, word := range words {

	// 	append(line, word)
	// 	append(line, "")
	// }
	return line
}

func leftAdjust(words []string, maxWidth int) string {
	line := strings.Join(words, " ")
	line = strings.Join([]string{line, gap(maxWidth - len(line))}, "")
	return line
}

func gap(length int) string {
	return strings.Repeat(" ", length)

}
