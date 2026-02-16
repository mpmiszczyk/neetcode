package neetcode

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_fullJustify(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		words    []string
		maxWidth int
		want     []string
	}{
		// {"empty produces empty", []string{}, 10, []string{}},
		// {"example 1",
		// 	[]string{"This", "is", "an", "example", "of", "text", "justification."},
		// 	16,
		// 	[]string{
		// 		"This    is    an",
		// 		"example  of text",
		// 		"justification.  ",
		// 	},
		// },
		// {"example 2",
		// 	[]string{"What", "must", "be", "acknowledgment", "shall", "be"},
		// 	16,
		// 	[]string{
		// 		"What   must   be",
		// 		"acknowledgment  ",
		// 		"shall be        ",
		// 	},
		// }
		{"just adjusting",
			[]string{"a", "b", "c"}, 3,
			[]string{"a b", "c  "}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, fullJustify(tt.words, tt.maxWidth), tt.name)
		})
	}
}
