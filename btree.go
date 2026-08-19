package main

import (
	"cmp"
	"fmt"
	"strings"
)

// Entry holds a key-value pair.
type Entry[K cmp.Ordered, V any] struct {
	Key   K
	Value V
}

// ============================================================================
// Standard B-Tree (Douglas Comer, 1979)
// ============================================================================

// BTreeNode represents a single node in a B-Tree.
type BTreeNode[K cmp.Ordered, V any] struct {
	Leaf     bool
	Entries  []Entry[K, V]
	Children []*BTreeNode[K, V]
}

// BTree implements a standard B-Tree with minimum degree t.
// Each node (except root) contains at least t-1 keys and at most 2t-1 keys.
type BTree[K cmp.Ordered, V any] struct {
	t    int
	root *BTreeNode[K, V]
}

// NewBTree creates a new B-Tree with minimum degree t (t >= 2).
func NewBTree[K cmp.Ordered, V any](t int) *BTree[K, V] {
	if t < 2 {
		panic("B-Tree degree t must be >= 2")
	}
	return &BTree[K, V]{
		t:    t,
		root: &BTreeNode[K, V]{Leaf: true},
	}
}

// Search searches for a key in the B-Tree and returns the value and true if found.
func (bt *BTree[K, V]) Search(key K) (V, bool) {
	return bt.searchNode(bt.root, key)
}

func (bt *BTree[K, V]) searchNode(node *BTreeNode[K, V], key K) (V, bool) {
	i := 0
	for i < len(node.Entries) && key > node.Entries[i].Key {
		i++
	}
	if i < len(node.Entries) && key == node.Entries[i].Key {
		return node.Entries[i].Value, true
	}
	if node.Leaf {
		var zero V
		return zero, false
	}
	return bt.searchNode(node.Children[i], key)
}

// Insert inserts a key-value pair into the B-Tree.
func (bt *BTree[K, V]) Insert(key K, value V) {
	root := bt.root

	// If key already exists in the tree, update its value
	if bt.updateIfExists(root, key, value) {
		return
	}

	// If root is full, tree grows in height
	if len(root.Entries) == 2*bt.t-1 {
		newRoot := &BTreeNode[K, V]{
			Leaf:     false,
			Children: []*BTreeNode[K, V]{root},
		}
		bt.splitChild(newRoot, 0)
		bt.root = newRoot
		bt.insertNonFull(newRoot, key, value)
	} else {
		bt.insertNonFull(root, key, value)
	}
}

func (bt *BTree[K, V]) updateIfExists(node *BTreeNode[K, V], key K, value V) bool {
	i := 0
	for i < len(node.Entries) && key > node.Entries[i].Key {
		i++
	}
	if i < len(node.Entries) && key == node.Entries[i].Key {
		node.Entries[i].Value = value
		return true
	}
	if node.Leaf {
		return false
	}
	return bt.updateIfExists(node.Children[i], key, value)
}

func (bt *BTree[K, V]) insertNonFull(node *BTreeNode[K, V], key K, value V) {
	i := len(node.Entries) - 1
	if node.Leaf {
		node.Entries = append(node.Entries, Entry[K, V]{})
		for i >= 0 && key < node.Entries[i].Key {
			node.Entries[i+1] = node.Entries[i]
			i--
		}
		node.Entries[i+1] = Entry[K, V]{Key: key, Value: value}
	} else {
		for i >= 0 && key < node.Entries[i].Key {
			i--
		}
		i++
		if len(node.Children[i].Entries) == 2*bt.t-1 {
			bt.splitChild(node, i)
			if key > node.Entries[i].Key {
				i++
			}
		}
		bt.insertNonFull(node.Children[i], key, value)
	}
}

func (bt *BTree[K, V]) splitChild(parent *BTreeNode[K, V], index int) {
	t := bt.t
	fullChild := parent.Children[index]
	sibling := &BTreeNode[K, V]{Leaf: fullChild.Leaf}

	medianEntry := fullChild.Entries[t-1]

	sibling.Entries = append(sibling.Entries, fullChild.Entries[t:]...)
	fullChild.Entries = fullChild.Entries[:t-1]

	if !fullChild.Leaf {
		sibling.Children = append(sibling.Children, fullChild.Children[t:]...)
		fullChild.Children = fullChild.Children[:t]
	}

	// Insert sibling into parent children
	parent.Children = append(parent.Children, nil)
	copy(parent.Children[index+2:], parent.Children[index+1:])
	parent.Children[index+1] = sibling

	// Insert medianEntry into parent entries
	parent.Entries = append(parent.Entries, Entry[K, V]{})
	copy(parent.Entries[index+1:], parent.Entries[index:])
	parent.Entries[index] = medianEntry
}

// Delete removes a key from the B-Tree. Returns true if removed, false if not found.
func (bt *BTree[K, V]) Delete(key K) bool {
	if _, found := bt.Search(key); !found {
		return false
	}
	bt.deleteInternal(bt.root, key)
	if len(bt.root.Entries) == 0 && !bt.root.Leaf {
		bt.root = bt.root.Children[0]
	}
	return true
}

func (bt *BTree[K, V]) deleteInternal(node *BTreeNode[K, V], key K) {
	t := bt.t
	idx := 0
	for idx < len(node.Entries) && key > node.Entries[idx].Key {
		idx++
	}

	if idx < len(node.Entries) && node.Entries[idx].Key == key {
		if node.Leaf {
			// Case 1: Key is in leaf
			node.Entries = append(node.Entries[:idx], node.Entries[idx+1:]...)
		} else {
			// Case 2: Key is in internal node
			if len(node.Children[idx].Entries) >= t {
				pred := bt.getPredecessor(node.Children[idx])
				node.Entries[idx] = pred
				bt.deleteInternal(node.Children[idx], pred.Key)
			} else if len(node.Children[idx+1].Entries) >= t {
				succ := bt.getSuccessor(node.Children[idx+1])
				node.Entries[idx] = succ
				bt.deleteInternal(node.Children[idx+1], succ.Key)
			} else {
				bt.merge(node, idx)
				bt.deleteInternal(node.Children[idx], key)
			}
		}
	} else {
		// Case 3: Key is not in this node
		if node.Leaf {
			return
		}

		if len(node.Children[idx].Entries) < t {
			if idx > 0 && len(node.Children[idx-1].Entries) >= t {
				bt.borrowFromPrev(node, idx)
			} else if idx < len(node.Children)-1 && len(node.Children[idx+1].Entries) >= t {
				bt.borrowFromNext(node, idx)
			} else {
				if idx < len(node.Children)-1 {
					bt.merge(node, idx)
				} else {
					bt.merge(node, idx-1)
					idx--
				}
			}
		}
		bt.deleteInternal(node.Children[idx], key)
	}
}

func (bt *BTree[K, V]) getPredecessor(node *BTreeNode[K, V]) Entry[K, V] {
	curr := node
	for !curr.Leaf {
		curr = curr.Children[len(curr.Children)-1]
	}
	return curr.Entries[len(curr.Entries)-1]
}

func (bt *BTree[K, V]) getSuccessor(node *BTreeNode[K, V]) Entry[K, V] {
	curr := node
	for !curr.Leaf {
		curr = curr.Children[0]
	}
	return curr.Entries[0]
}

func (bt *BTree[K, V]) borrowFromPrev(parent *BTreeNode[K, V], childIdx int) {
	child := parent.Children[childIdx]
	sibling := parent.Children[childIdx-1]

	child.Entries = append([]Entry[K, V]{parent.Entries[childIdx-1]}, child.Entries...)
	parent.Entries[childIdx-1] = sibling.Entries[len(sibling.Entries)-1]
	sibling.Entries = sibling.Entries[:len(sibling.Entries)-1]

	if !child.Leaf {
		child.Children = append([]*BTreeNode[K, V]{sibling.Children[len(sibling.Children)-1]}, child.Children...)
		sibling.Children = sibling.Children[:len(sibling.Children)-1]
	}
}

func (bt *BTree[K, V]) borrowFromNext(parent *BTreeNode[K, V], childIdx int) {
	child := parent.Children[childIdx]
	sibling := parent.Children[childIdx+1]

	child.Entries = append(child.Entries, parent.Entries[childIdx])
	parent.Entries[childIdx] = sibling.Entries[0]
	sibling.Entries = sibling.Entries[1:]

	if !child.Leaf {
		child.Children = append(child.Children, sibling.Children[0])
		sibling.Children = sibling.Children[1:]
	}
}

func (bt *BTree[K, V]) merge(parent *BTreeNode[K, V], childIdx int) {
	child := parent.Children[childIdx]
	sibling := parent.Children[childIdx+1]

	child.Entries = append(child.Entries, parent.Entries[childIdx])
	child.Entries = append(child.Entries, sibling.Entries...)

	if !child.Leaf {
		child.Children = append(child.Children, sibling.Children...)
	}

	parent.Entries = append(parent.Entries[:childIdx], parent.Entries[childIdx+1:]...)
	parent.Children = append(parent.Children[:childIdx+1], parent.Children[childIdx+2:]...)
}

// InOrder returns all entries in ascending key order.
func (bt *BTree[K, V]) InOrder() []Entry[K, V] {
	var result []Entry[K, V]
	bt.traverseInOrder(bt.root, &result)
	return result
}

func (bt *BTree[K, V]) traverseInOrder(node *BTreeNode[K, V], result *[]Entry[K, V]) {
	if node == nil {
		return
	}
	for i := 0; i < len(node.Entries); i++ {
		if !node.Leaf {
			bt.traverseInOrder(node.Children[i], result)
		}
		*result = append(*result, node.Entries[i])
	}
	if !node.Leaf {
		bt.traverseInOrder(node.Children[len(node.Entries)], result)
	}
}

// PrintTree prints a visual text representation of the tree structure.
func (bt *BTree[K, V]) PrintTree() {
	bt.printNode(bt.root, 0)
}

func (bt *BTree[K, V]) printNode(node *BTreeNode[K, V], level int) {
	if node == nil {
		return
	}
	var keys []string
	for _, e := range node.Entries {
		keys = append(keys, fmt.Sprintf("%v", e.Key))
	}
	leafSuffix := ""
	if node.Leaf {
		leafSuffix = " (leaf)"
	}
	fmt.Printf("%s[%s]%s\n", strings.Repeat("  ", level), strings.Join(keys, ", "), leafSuffix)
	if !node.Leaf {
		for _, child := range node.Children {
			bt.printNode(child, level+1)
		}
	}
}

// ============================================================================
// B+ Tree (Douglas Comer, 1979)
// ============================================================================

// BPlusNode represents a node in a B+ Tree.
type BPlusNode[K cmp.Ordered, V any] struct {
	Leaf     bool
	Keys     []K
	Values   []V              // Populated only in leaf nodes
	Children []*BPlusNode[K, V] // Populated only in internal nodes
	Next     *BPlusNode[K, V] // Pointer to next leaf node for fast range scan
}

// BPlusTree implements a B+ Tree where all records reside in the leaves.
type BPlusTree[K cmp.Ordered, V any] struct {
	order    int
	maxKeys  int
	root     *BPlusNode[K, V]
	headLeaf *BPlusNode[K, V]
}

// NewBPlusTree creates a new B+ Tree of given order (order >= 3).
func NewBPlusTree[K cmp.Ordered, V any](order int) *BPlusTree[K, V] {
	if order < 3 {
		panic("B+ Tree order must be >= 3")
	}
	root := &BPlusNode[K, V]{Leaf: true}
	return &BPlusTree[K, V]{
		order:    order,
		maxKeys:  order - 1,
		root:     root,
		headLeaf: root,
	}
}

// Search retrieves the value for a given key.
func (bpt *BPlusTree[K, V]) Search(key K) (V, bool) {
	leaf := bpt.findLeaf(bpt.root, key)
	for i, k := range leaf.Keys {
		if k == key {
			return leaf.Values[i], true
		}
	}
	var zero V
	return zero, false
}

func (bpt *BPlusTree[K, V]) findLeaf(node *BPlusNode[K, V], key K) *BPlusNode[K, V] {
	if node.Leaf {
		return node
	}
	for i, k := range node.Keys {
		if key < k {
			return bpt.findLeaf(node.Children[i], key)
		}
	}
	return bpt.findLeaf(node.Children[len(node.Keys)], key)
}

// RangeSearch returns all key-value entries in range [low, high] inclusive.
func (bpt *BPlusTree[K, V]) RangeSearch(low, high K) []Entry[K, V] {
	var result []Entry[K, V]
	curr := bpt.findLeaf(bpt.root, low)
	for curr != nil {
		for i, k := range curr.Keys {
			if k > high {
				return result
			}
			if k >= low {
				result = append(result, Entry[K, V]{Key: k, Value: curr.Values[i]})
			}
		}
		curr = curr.Next
	}
	return result
}

// Insert inserts or updates a key-value pair in the B+ Tree.
func (bpt *BPlusTree[K, V]) Insert(key K, value V) {
	leaf := bpt.findLeaf(bpt.root, key)

	for i, k := range leaf.Keys {
		if k == key {
			leaf.Values[i] = value
			return
		}
	}

	i := 0
	for i < len(leaf.Keys) && key > leaf.Keys[i] {
		i++
	}

	leaf.Keys = append(leaf.Keys, key)
	copy(leaf.Keys[i+1:], leaf.Keys[i:])
	leaf.Keys[i] = key

	leaf.Values = append(leaf.Values, value)
	copy(leaf.Values[i+1:], leaf.Values[i:])
	leaf.Values[i] = value

	if len(leaf.Keys) > bpt.maxKeys {
		promotedKey, newLeaf := bpt.splitLeaf(leaf)
		if bpt.root == leaf {
			newRoot := &BPlusNode[K, V]{
				Leaf:     false,
				Keys:     []K{promotedKey},
				Children: []*BPlusNode[K, V]{leaf, newLeaf},
			}
			bpt.root = newRoot
		} else {
			bpt.insertIntoParent(leaf, promotedKey, newLeaf)
		}
	}
}

func (bpt *BPlusTree[K, V]) splitLeaf(leaf *BPlusNode[K, V]) (K, *BPlusNode[K, V]) {
	mid := len(leaf.Keys) / 2
	newLeaf := &BPlusNode[K, V]{Leaf: true}

	newLeaf.Keys = append(newLeaf.Keys, leaf.Keys[mid:]...)
	newLeaf.Values = append(newLeaf.Values, leaf.Values[mid:]...)

	leaf.Keys = leaf.Keys[:mid]
	leaf.Values = leaf.Values[:mid]

	newLeaf.Next = leaf.Next
	leaf.Next = newLeaf

	return newLeaf.Keys[0], newLeaf
}

func (bpt *BPlusTree[K, V]) insertIntoParent(leftChild *BPlusNode[K, V], key K, rightChild *BPlusNode[K, V]) {
	parent := bpt.findParent(bpt.root, leftChild)
	if parent == nil {
		return
	}

	i := 0
	for i < len(parent.Keys) && key > parent.Keys[i] {
		i++
	}

	parent.Keys = append(parent.Keys, key)
	copy(parent.Keys[i+1:], parent.Keys[i:])
	parent.Keys[i] = key

	parent.Children = append(parent.Children, nil)
	copy(parent.Children[i+2:], parent.Children[i+1:])
	parent.Children[i+1] = rightChild

	if len(parent.Keys) > bpt.maxKeys {
		promotedKey, newInternal := bpt.splitInternal(parent)
		if bpt.root == parent {
			newRoot := &BPlusNode[K, V]{
				Leaf:     false,
				Keys:     []K{promotedKey},
				Children: []*BPlusNode[K, V]{parent, newInternal},
			}
			bpt.root = newRoot
		} else {
			bpt.insertIntoParent(parent, promotedKey, newInternal)
		}
	}
}

func (bpt *BPlusTree[K, V]) splitInternal(node *BPlusNode[K, V]) (K, *BPlusNode[K, V]) {
	mid := len(node.Keys) / 2
	promotedKey := node.Keys[mid]

	newInternal := &BPlusNode[K, V]{Leaf: false}
	newInternal.Keys = append(newInternal.Keys, node.Keys[mid+1:]...)
	newInternal.Children = append(newInternal.Children, node.Children[mid+1:]...)

	node.Keys = node.Keys[:mid]
	node.Children = node.Children[:mid+1]

	return promotedKey, newInternal
}

func (bpt *BPlusTree[K, V]) findParent(current, target *BPlusNode[K, V]) *BPlusNode[K, V] {
	if current.Leaf || len(current.Children) == 0 {
		return nil
	}
	for _, child := range current.Children {
		if child == target {
			return current
		}
		if res := bpt.findParent(child, target); res != nil {
			return res
		}
	}
	return nil
}

// PrintTree prints the B+ tree structure.
func (bpt *BPlusTree[K, V]) PrintTree() {
	bpt.printNode(bpt.root, 0)
}

func (bpt *BPlusTree[K, V]) printNode(node *BPlusNode[K, V], level int) {
	if node == nil {
		return
	}
	var keys []string
	for _, k := range node.Keys {
		keys = append(keys, fmt.Sprintf("%v", k))
	}
	leafSuffix := ""
	if node.Leaf {
		leafSuffix = " (leaf)"
	}
	fmt.Printf("%s[%s]%s\n", strings.Repeat("  ", level), strings.Join(keys, ", "), leafSuffix)
	if !node.Leaf {
		for _, child := range node.Children {
			bpt.printNode(child, level+1)
		}
	}
}
