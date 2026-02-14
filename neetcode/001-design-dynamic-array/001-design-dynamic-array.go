// Package neetcode contains solutions to the NeetCodeg
package neetcode

import "fmt"

const fragmentSize = 8

type DynamicArray struct {
	capacity int
	size     int
	arrays   [][]int
}

func NewDynamicArray(capacity int) *DynamicArray {

	fragments := (capacity + fragmentSize - 1) / fragmentSize

	da := DynamicArray{
		capacity: capacity,
		size:     0,
		arrays:   make([][]int, fragments),
	}

	for i := 0; i < fragments; i++ {
		da.arrays[i] = make([]int, fragmentSize)
	}

	return &da
}

func (da *DynamicArray) coordinates(i int) (int, int) {
	fragment := i / fragmentSize
	index := i % fragmentSize

	return fragment, index
}

func (da *DynamicArray) Get(i int) int {
	fragment, index := da.coordinates(i)
	return da.arrays[fragment][index]
}

func (da *DynamicArray) Set(i int, n int) {
	fragment, index := da.coordinates(i)
	da.arrays[fragment][index] = n
}

func (da *DynamicArray) Pushback(n int) {
	if da.GetSize() >= da.GetCapacity() {
		da.resize()
	}

	fragment, index := da.coordinates(da.size)
	da.arrays[fragment][index] = n
	da.size++
}

func (da *DynamicArray) Popback() int {
	da.size--
	return da.Get(da.size)
}

func (da *DynamicArray) getFragmentsCount(i int) {

}

func (da *DynamicArray) resize() {
	da.capacity = da.capacity * 2

	newFragmentsCount := (da.capacity + fragmentSize - 1) / fragmentSize
	newArrays := make([][]int, newFragmentsCount)

	oldFragmentsCount := len(da.arrays)

	fmt.Println(">>> resizing() ", "newFragmentsCount: ", newFragmentsCount, "oldFragmentsCount: ", oldFragmentsCount)
	fmt.Println("... resizing() ", "da.capacity: ", da.capacity, "da.size: ", da.size)

	for i := 0; i < oldFragmentsCount; i++ {
		newArrays[i] = da.arrays[i]
	}

	for i := oldFragmentsCount; i < newFragmentsCount; i++ {
		newArrays[i] = make([]int, fragmentSize)
	}

	da.arrays = newArrays
}

func (da *DynamicArray) GetSize() int {
	return da.size
}

func (da *DynamicArray) GetCapacity() int {
	return da.capacity
}
