package main

type listNode struct {
	value int
	next  *listNode
	prev  *listNode
}

type LinkedList struct {
	head *listNode
	tail *listNode
	size int
}

func NewLinkedList() LinkedList {
	return LinkedList{}
}

func (ll *LinkedList) PushFront(value int) {
	newHead := &listNode{value: value}

	// you can remove this condition using dummy
	// nodes, for this you can ask the AI to
	// rewrite this code using dummy nodes, but
	// this solution was written for ease of understanding

	if ll.head == nil {
		ll.head = newHead
		ll.tail = newHead
	} else {
		newHead.next = ll.head
		ll.head.prev = newHead
		ll.head = newHead
	}

	ll.size++
}

func (ll *LinkedList) PushBack(value int) {
	newTail := &listNode{value: value}

	// you can remove this condition using dummy
	// nodes, for this you can ask the AI to
	// rewrite this code using dummy nodes, but
	// this solution was written for ease of understanding

	if ll.tail == nil {
		ll.head = newTail
		ll.tail = newTail
	} else {
		newTail.prev = ll.tail
		ll.tail.next = newTail
		ll.tail = newTail
	}

	ll.size++
}

func (ll *LinkedList) PopFront() {
	if ll.head == nil {
		return
	}

	// you can remove this condition using dummy
	// nodes, for this you can ask the AI to
	// rewrite this code using dummy nodes, but
	// this solution was written for ease of understanding

	if ll.head.next == nil {
		ll.head = nil
		ll.tail = nil
	} else {
		ll.head = ll.head.next
		ll.head.prev = nil
	}

	ll.size--
}

func (ll *LinkedList) PopBack() {
	if ll.tail == nil {
		return
	}

	// you can remove this condition using dummy
	// nodes, for this you can ask the AI to
	// rewrite this code using dummy nodes, but
	// this solution was written for ease of understanding

	if ll.tail.prev == nil {
		ll.head = nil
		ll.tail = nil
	} else {
		ll.tail = ll.tail.prev
		ll.tail.next = nil
	}

	ll.size--
}

func (ll *LinkedList) Front() (int, bool) {
	if ll.head == nil {
		return 0, false
	}

	return ll.head.value, true
}

func (ll *LinkedList) Back() (int, bool) {
	if ll.tail == nil {
		return 0, false
	}

	return ll.tail.value, true
}

func (ll *LinkedList) Size() int {
	return ll.size
}
