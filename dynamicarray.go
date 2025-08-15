package main

type DynamicArray struct {
	data []int

	// len and cap are inside data, but
	// we additionally use size and capacity
	// for clarity and ease of implementation

	size     int
	capacity int
}

func NewDynamicArray() DynamicArray {
	return DynamicArray{}
}

func (da *DynamicArray) PushFront(value int) {
	if da.size == da.capacity {
		da.grow()
	}

	for idx := da.size; idx > 0; idx-- {
		da.data[idx] = da.data[idx-1]
	}

	da.data[0] = value
	da.size++
}

func (da *DynamicArray) PushBack(value int) {
	if da.size == da.capacity {
		da.grow()
	}

	da.data[da.size] = value
	da.size++
}

func (da *DynamicArray) grow() {
	newCapacity := da.capacity * 2
	if newCapacity == 0 {
		const defaultCapacity = 4
		newCapacity = defaultCapacity
	}

	newData := make([]int, newCapacity)
	copy(newData, da.data[:da.size])
	da.data = newData
	da.capacity = newCapacity
}

func (da *DynamicArray) PopFront() {
	if da.size == 0 {
		return
	}

	for idx := 0; idx < da.size-1; idx++ {
		da.data[idx] = da.data[idx+1]
	}

	// we do not zero out the element, taking
	// into account that it can be reassigned later

	da.size--
}

func (da *DynamicArray) PopBack() {
	if da.size == 0 {
		return
	}

	// we do not zero out the element, taking
	// into account that it can be reassigned later

	da.size--
}

func (da *DynamicArray) Front() (int, bool) {
	if da.size == 0 {
		return 0, false
	}

	return da.data[0], true
}

func (da *DynamicArray) Back() (int, bool) {
	if da.size == 0 {
		return 0, false
	}

	return da.data[da.size-1], true
}

func (da *DynamicArray) At(index int) (int, bool) {
	if index < 0 || index >= da.size {
		return 0, false
	}

	return da.data[index], true
}

func (da *DynamicArray) Size() int {
	return da.size
}

func (da *DynamicArray) Capacity() int {
	return da.capacity
}
