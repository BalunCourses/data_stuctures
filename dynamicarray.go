package main

type DynamicArray struct {
	data     []int
	size     int
	capacity int
}

func (da *DynamicArray) PushFront(value int) {

}

func (da *DynamicArray) PushBack(value int) {

}

func (da *DynamicArray) PopFront() {

}

func (da *DynamicArray) PopBack() {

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
