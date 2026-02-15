package neetcode

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_getConcatenation(t *testing.T) {
	tests := []struct {
		// Named input parameters for target function.
		nums []int
		want []int
		name string // description of this test case
	}{
		{[]int{1}, []int{1, 1}, "double an single number"},
		{[]int{}, []int{}, "double of nothing is noting"},
		{[]int{1, 2, 3}, []int{1, 2, 3, 1, 2, 3}, "double of three numbers"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, getConcatenation(tt.nums), tt.name)
		})
	}
}
