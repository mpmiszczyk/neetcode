// Package neetcode contains solutions to the NeetCodeg
package neetcode

type DynamicArray struct {
	Capacity int
	Size     int
	Array    []int
}

func NewDynamicArray(capacity int) *DynamicArray {
	return &DynamicArray{
		Capacity: capacity,
		Array:    make([]int, capacity),
		Size:     0,
	}
}

func (da *DynamicArray) Get(i int) int {
	return da.Array[i]
}

func (da *DynamicArray) Set(i int, n int) {
	da.Array[i] = n
}

func (da *DynamicArray) Pushback(n int) {
	if da.GetSize() >= da.GetCapacity() {
		da.resize()
	}

	pushed := da.Array[n]
	for i := n; i < da.GetSize(); i++ {
		da.Set(i, da.Get(i+1))
	}
	da.Set(pushed, da.GetSize())
}

func (da *DynamicArray) Popback() int {
	last := da.Array[da.Size]
	da.Set(last, 0)
	da.Size--
	return last
}

func (da *DynamicArray) resize() {
	new := make([]int, da.Capacity*2)

	for i := 0; i < da.GetSize(); i++ {
		new[i] = da.Array[i]
	}

	da.Array = new
}

func (da *DynamicArray) GetSize() int {
	return da.Size
}

func (da *DynamicArray) GetCapacity() int {
	return da.Capacity
}
