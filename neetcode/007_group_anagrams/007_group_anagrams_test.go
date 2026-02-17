package neetcode

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_groupAnagrams(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		strs []string
		want [][]string
	}{
		{"different words in different lists",
			[]string{"act", "pots"},
			[][]string{{"act"}, {"pots"}}},
		{"group same words into same list",
			[]string{"act", "cat"},
			[][]string{{"act", "cat"}}},
		{"group two, keep one separate",
			[]string{"act", "cat", "post", "stop"},
			[][]string{{"act", "cat"}, {"post", "stop"}}},
		{"example 1",
			[]string{"act", "pots", "tops", "cat", "stop", "hat"},
			[][]string{{"hat"}, {"act", "cat"}, {"pots", "tops", "stop"}}},
		{"example 2",
			[]string{"x"},
			[][]string{{"x"}}},
		{"example 3",
			[]string{""},
			[][]string{{""}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.ElementsMatch(
				t,
				tt.want,
				groupAnagrams(tt.strs),
				tt.name)
		})
	}
}
