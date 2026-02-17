package neetcode

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_isAnagram(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		s    string
		t    string
		want bool
	}{
		{"just an a", "b", "b", true},
		{"example 1", "racecar", "carrace", true},
		{"example 2", "jar", "jam", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, isAnagram(tt.s, tt.t), tt.name)
		})
	}
}
