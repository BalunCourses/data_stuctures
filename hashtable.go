package main

type pairListNode struct {
	key   int
	value int
	next  *pairListNode
}

type HashTable struct {
	data []*pairListNode

	// len and cap are inside data, but
	// we additionally use size and capacity
	// for clarity and ease of implementation

	capacity int
	size     int
}

func NewHashTable() HashTable {
	const defaultCapacity = 4
	return HashTable{
		data:     make([]*pairListNode, defaultCapacity),
		capacity: defaultCapacity,
		size:     0,
	}
}

func (ht *HashTable) Insert(key, value int) {
	const loadFactorThreshold = 0.7
	if float64(ht.size)/float64(ht.capacity) > loadFactorThreshold {
		ht.rehash()
	}

	idx := ht.hash(key)
	node := ht.data[idx]
	for node != nil {
		if node.key == key {
			node.value = value
			return
		}

		node = node.next
	}

	newNode := &pairListNode{
		key:   key,
		value: value,
		next:  ht.data[idx],
	}

	ht.data[idx] = newNode
	ht.size++
}

func (ht *HashTable) rehash() {
	oldData := ht.data
	oldCapacity := ht.capacity

	newCapacity := oldCapacity * 2
	ht.data = make([]*pairListNode, newCapacity)
	ht.capacity = newCapacity
	ht.size = 0

	for idx := 0; idx < oldCapacity; idx++ {
		current := oldData[idx]
		for current != nil {
			ht.Insert(current.key, current.value)
			current = current.next
		}
	}
}

func (ht *HashTable) Erase(key int) {
	idx := ht.hash(key)
	head := ht.data[idx]
	if head == nil {
		return
	}

	if head.key == key {
		ht.data[idx] = head.next
		ht.size--
		return
	}

	previous := head
	current := head.next

	for current != nil {
		if current.key == key {
			previous.next = current.next
			ht.size--
			return
		}

		previous = current
		current = current.next
	}
}

func (ht *HashTable) Get(key int) (int, bool) {
	idx := ht.hash(key)
	node := ht.data[idx]
	for node != nil {
		if node.key == key {
			return node.value, true
		}

		node = node.next
	}

	return 0, false
}

func (ht *HashTable) Size() int {
	return ht.size
}

func (ht *HashTable) hash(key int) int {
	if key < 0 {
		key = -key
	}

	return key % ht.capacity
}
