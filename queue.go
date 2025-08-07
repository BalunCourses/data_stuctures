package main

type Queue struct {
	head *listNode
	tail *listNode
	size int
}

func NewQueue() Queue {
	return Queue{}
}

func (q *Queue) Push(value int) {
	newNode := &listNode{value: value}

	if q.head == nil {
		q.head = newNode
		q.tail = newNode
	} else {
		q.tail.next = newNode
		q.tail = newNode
	}

	q.size++
}

func (q *Queue) Pop() {
	if q.head == nil {
		return
	}

	q.head = q.head.next
	if q.head == nil {
		q.tail = nil
	}

	q.size--
}

func (q *Queue) Front() (int, bool) {
	if q.head == nil {
		return 0, false
	}

	return q.head.value, true
}

func (q *Queue) Back() (int, bool) {
	if q.tail == nil {
		return 0, false
	}

	return q.tail.value, true
}

func (q *Queue) Size() int {
	return q.size
}
