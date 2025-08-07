package main

// treeNode represents a node in a binary tree
type treeNode struct {
	value int
	left  *treeNode
	right *treeNode
}

// BinarySearchTree represents a binary search tree data structure
type BinarySearchTree struct {
	size int
	root *treeNode
}

// NewBinarySearchTree creates and returns a new, empty BinarySearchTree
func NewBinarySearchTree() BinarySearchTree {
	return BinarySearchTree{}
}

// Insert adds a new value into the BinarySearchTree, if the value
// already exists, it is placed in the left subtree (handling duplicates)
func (bst *BinarySearchTree) Insert(value int) {
	var impl func(*treeNode, int) *treeNode
	impl = func(node *treeNode, key int) *treeNode {
		if node == nil {
			return &treeNode{value: key}
		}

		if key > node.value {
			node.right = impl(node.right, key)
		} else {
			node.left = impl(node.left, key)
		}

		return node
	}

	bst.root = impl(bst.root, value)
	bst.size++
}

// Erase removes an integer value from the BinarySearchTree,
// if the value is not found, the tree remains unchanged,
// if a node with two children is removed, its value is replaced by the
// smallest value in its right subtree (in-order successor), and that
// successor node is then removed.
func (bst *BinarySearchTree) Erase(value int) {
	var impl func(*treeNode, int) *treeNode
	impl = func(node *treeNode, key int) *treeNode {
		if node == nil {
			return nil
		} else if key > node.value {
			node.right = impl(node.right, key)
		} else if key < node.value {
			node.left = impl(node.left, key)
		} else {
			if node.left == nil {
				return node.right
			} else if node.right == nil {
				return node.left
			}

			min := node.right
			for min.left != nil {
				min = min.left
			}

			node.value = min.value
			node.right = impl(node.right, node.value)
		}

		return node
	}

	bst.root = impl(bst.root, value)
	bst.size--
}

// Find checks if an value exists in the BinarySearchTree,
// it returns true if the value is found, otherwise false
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

// Size returns the number of elements currently in the BinarySearchTree
func (bst *BinarySearchTree) Size() int {
	return bst.size
}
