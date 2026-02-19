package neetcode

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_topKFrequent(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		nums []int
		k    int
		want []int
	}{
		{"example 1", []int{1, 2, 2, 3, 3, 3}, 2, []int{2, 3}},
		{"example 2", []int{7, 7}, 1, []int{7}},
		{"test case 13`", []int{3, 2, 3, 1, 2, 4, 5, 5, 6, 7, 7, 8, 2, 3, 1, 1, 1, 10, 11, 5, 6, 2, 4, 7, 8, 5, 6}, 10, []int{5, 2, 1, 7, 3, 6, 8, 4, 10, 11}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.ElementsMatch(t, tt.want, topKFrequent(tt.nums, tt.k), tt.name)
		})
	}
}
