// Package neetcode contains solutions to the NeetCodeg
package neetcode

type DynamicArray struct {
	capacity int
	size     int
	array    []int
}

func NewDynamicArray(capacity int) *DynamicArray {
	return &DynamicArray{
		capacity: capacity,
		size:     0,
		array:    make([]int, capacity),
	}
}

func (da *DynamicArray) Get(i int) int {
	return da.array[i]
}

func (da *DynamicArray) Set(i int, n int) {
	da.array[i] = n
}

func (da *DynamicArray) Pushback(n int) {
	if da.GetSize() >= da.GetCapacity() {
		da.resize()
	}

	da.array[da.size] = n
	da.size++
}

func (da *DynamicArray) Popback() int {
	da.size--
	return da.array[da.size]
}

func (da *DynamicArray) resize() {
	da.capacity = da.capacity * 2
	new := make([]int, da.capacity)

	for i := 0; i < da.GetSize(); i++ {
		new[i] = da.array[i]
	}

	da.array = new
}

func (da *DynamicArray) GetSize() int {
	return da.size
}

func (da *DynamicArray) GetCapacity() int {
	return da.capacity
}
