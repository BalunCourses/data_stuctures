package main

type treeNode struct {
	value int
	left  *treeNode
	right *treeNode
}

type BinarySearchTree struct {
	size int
	root *treeNode
}

func NewBinarySearchTree() BinarySearchTree {
	return BinarySearchTree{}
}

func (bst *BinarySearchTree) Insert(value int) {
	bst.root = bst.insertRecursive(bst.root, value)
	bst.size++
}

func (bst *BinarySearchTree) insertRecursive(node *treeNode, value int) *treeNode {
	if node == nil {
		return &treeNode{value: value}
	}

	if value > node.value {
		node.right = bst.insertRecursive(node.right, value)
	} else {
		node.left = bst.insertRecursive(node.left, value)
	}

	return node
}

func (bst *BinarySearchTree) Erase(value int) {
	var deleted bool
	bst.root, deleted = bst.eraseRecursive(bst.root, value)
	if deleted {
		bst.size--
	}
}

func (bst *BinarySearchTree) eraseRecursive(node *treeNode, value int) (*treeNode, bool) {
	if node == nil {
		return nil, false
	} else if value > node.value {
		newNode, deleted := bst.eraseRecursive(node.right, value)
		node.right = newNode
		return node, deleted
	} else if value < node.value {
		newNode, deleted := bst.eraseRecursive(node.left, value)
		node.left = newNode
		return node, deleted
	} else {
		if node.left == nil {
			return node.right, true
		} else if node.right == nil {
			return node.left, true
		}

		minNode := node.right
		for minNode.left != nil {
			minNode = minNode.left
		}

		node.value = minNode.value
		newNode, deleted := bst.eraseRecursive(node.right, minNode.value)
		node.right = newNode
		return node, deleted
	}
}

func (bst *BinarySearchTree) Find(value int) bool {
	iterator := bst.root
	for iterator != nil {
		if value > iterator.value {
			iterator = iterator.right
		} else if value < iterator.value {
			iterator = iterator.left
		} else {
			return true
		}
	}

	return false
}

func (bst *BinarySearchTree) Size() int {
	return bst.size
}
