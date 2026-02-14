package neetcode

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateAnDynamicArrayForGivenSize(t *testing.T) {
	want := 6

	da := NewDynamicArray(want)
	got := da.GetSize()

	assert.Equal(t, want, got, "Expected size of the dynamic array to be %d, but got %d")
}
