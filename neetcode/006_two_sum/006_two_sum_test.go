package neetcode

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_twoSum(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		nums   []int
		target int
		want   []int
	}{
		{"example 1", []int{3, 4, 5, 6}, 7, []int{0, 1}},
		{"example 2", []int{4, 5, 6}, 10, []int{0, 2}},
		{"example 3", []int{5, 5}, 10, []int{0, 1}},
		{"example 4", []int{2, 5, 5, 11}, 10, []int{1, 2}},
		{"my check for third version", []int{2, 2, 5}, 7, []int{0, 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, twoSum(tt.nums, tt.target), tt.name)
		})
	}
}
