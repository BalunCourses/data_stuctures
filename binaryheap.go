package main

type BinaryHeap struct {
	data []int
}

func NewBinaryHeap() BinaryHeap {
	return BinaryHeap{}
}

func (bh *BinaryHeap) Insert(value int) {
	bh.data = append(bh.data, value)
	bh.siftUp(len(bh.data) - 1)
}

func (bh *BinaryHeap) siftUp(idx int) {
	for idx > 0 {
		parentIdx := (idx - 1) / 2
		if bh.data[idx] > bh.data[parentIdx] {
			bh.data[idx], bh.data[parentIdx] = bh.data[parentIdx], bh.data[idx]
			idx = parentIdx
		} else {
			break
		}
	}
}

func (bh *BinaryHeap) EraseMax() {
	if len(bh.data) == 0 {
		return
	}

	bh.data[0] = bh.data[len(bh.data)-1]
	bh.data = bh.data[:len(bh.data)-1]

	if len(bh.data) != 0 {
		bh.siftDown(0)
	}
}

func (bh *BinaryHeap) siftDown(idx int) {
	for {
		leftChildIdx := 2*idx + 1
		rightChildIdx := 2*idx + 2
		largestIdx := idx

		if leftChildIdx < len(bh.data) && bh.data[leftChildIdx] > bh.data[largestIdx] {
			largestIdx = leftChildIdx
		}

		if rightChildIdx < len(bh.data) && bh.data[rightChildIdx] > bh.data[largestIdx] {
			largestIdx = rightChildIdx
		}

		if largestIdx != idx {
			bh.data[idx], bh.data[largestIdx] = bh.data[largestIdx], bh.data[idx]
			idx = largestIdx
		} else {
			break
		}
	}
}

func (bh *BinaryHeap) Max() (int, bool) {
	if len(bh.data) == 0 {
		return 0, false
	}

	return bh.data[0], true
}

func (bh *BinaryHeap) Size() int {
	return len(bh.data)
}
