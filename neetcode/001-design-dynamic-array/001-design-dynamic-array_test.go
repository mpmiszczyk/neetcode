package neetcode

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateAnDynamicArrayForGivenSize(t *testing.T) {
	capacity := 6
	size := 0
	da := NewDynamicArray(capacity)

	assert.Equal(t, capacity, da.GetCapacity())
	assert.Equal(t, size, da.GetSize())

}

func TestSetAndGetElementInDynamicArray(t *testing.T) {
	da := NewDynamicArray(1)
	da.Pushback(1)
	assert.Equal(t, 1, da.GetCapacity())

	da.Pushback(2)
	assert.Equal(t, 2, da.GetCapacity())
}

func TestPopbackAfterPushing(t *testing.T) {

	setOver := 0
	first := 1
	second := 2
	capacity := 4
	da := NewDynamicArray(capacity)

	da.Pushback(first)
	da.Set(0, setOver)
	da.Pushback(second)
	assert.Equal(t, setOver, da.Get(0))
	assert.Equal(t, second, da.Get(1))
	assert.Equal(t, capacity, da.GetCapacity())
	assert.Equal(t, 2, da.GetSize())
	assert.Equal(t, second, da.Popback())
}
