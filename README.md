# The Ubiquitous B-Tree (Go Toy Implementation)

This project contains a Go implementation of the data structures and algorithms described in Douglas Comer's survey paper:

> Douglas Comer. *The Ubiquitous B-Tree*. ACM Computing Surveys (CSUR), 11(2):121-137, 1979.

## Overview

The repository contains implementations of two primary tree variants presented in the paper:

1. **Standard B-Tree (`BTree[K, V]`)**:
   - Generic key-value balanced search tree parameterized with minimum degree `t` (`t >= 2`).
   - Every node (except the root) contains between `t - 1` and `2t - 1` keys.
   - Proactive node splitting on insertion when a node reaches maximum capacity (`2t - 1` keys).
   - Full deletion support handling leaf deletion, replacement by in-order predecessor/successor, key redistribution/borrowing between siblings, and child node concatenation/merging.
   - Ascending in-order traversal.
   - Text-based tree visualization.

2. **B+ Tree (`BPlusTree[K, V]`)**:
   - All actual data records reside exclusively in leaf nodes.
   - Internal nodes serve strictly as index routers with separation keys.
   - Leaf nodes are linked sequentially in a singly linked list (`Next`), enabling sequential range queries (`RangeSearch`).

## Project Structure

- [btree.go](file:///Users/ceth/Documents/code/experiments/ubiquitous%20b-tree/btree.go): Core implementation of `BTree` and `BPlusTree`.
- [btree_test.go](file:///Users/ceth/Documents/code/experiments/ubiquitous%20b-tree/btree_test.go): Comprehensive unit tests covering search, insert, delete, traversal, and randomized workloads.
- [main.go](file:///Users/ceth/Documents/code/experiments/ubiquitous%20b-tree/main.go): Demo program illustrating tree operations and structure printing.

## Running Tests

Run all unit tests with:

```bash
go test -v ./...
```

## Running the Demo

Execute the demo application with:

```bash
go run .
```

## Example Usage

### Standard B-Tree

```go
package main

import (
	"fmt"
)

func main() {
	// Initialize B-Tree with degree t=2
	tree := NewBTree[int, string](2)

	// Insert key-value pairs
	tree.Insert(10, "value_10")
	tree.Insert(20, "value_20")
	tree.Insert(5, "value_5")

	// Search for keys
	if val, ok := tree.Search(10); ok {
		fmt.Printf("Found: %s\n", val)
	}

	// Delete key
	tree.Delete(5)

	// Visualize tree
	tree.PrintTree()
}
```

### B+ Tree

```go
package main

import (
	"fmt"
)

func main() {
	// Initialize B+ Tree with order 4
	bplus := NewBPlusTree[int, string](4)

	// Insert keys
	bplus.Insert(10, "data_10")
	bplus.Insert(20, "data_20")
	bplus.Insert(30, "data_30")

	// Range query [10, 25]
	results := bplus.RangeSearch(10, 25)
	for _, entry := range results {
		fmt.Printf("Key: %d, Value: %s\n", entry.Key, entry.Value)
	}
}
```
