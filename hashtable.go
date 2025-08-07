package main

type pairListNode struct {
	key   int
	value int
	next  *pairListNode
}

type HashTable struct {
	data []*pairListNode
}

func NewHashTable() HashTable {
	return HashTable{}
}
