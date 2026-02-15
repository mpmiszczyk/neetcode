package neetcode

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_hasDuplicate(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		nums []int
		want bool
	}{
		{"empty array does not have duplicates", []int{}, false},
		{"single entry does not have duplicates", []int{1}, false},
		{"two different entries does not have duplicates", []int{1, 2}, false},
		{"two same entries does have duplicates", []int{1, 1}, true},
		{"three different entries does not have duplicates", []int{1, 2, 3}, false},
		{"three entries with a duplicate does have duplicates", []int{1, 2, 1}, true},
		{"clear duplicates", []int{1, 2, 3, 1, 2, 3}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, hasDuplicate(tt.nums), tt.name)
		})
	}
}
