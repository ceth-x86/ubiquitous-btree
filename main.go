package main

import (
	"fmt"
)

func main() {
	fmt.Println("=== Standard B-Tree Demo (Douglas Comer, 1979) ===")
	btree := NewBTree[int, string](2)
	keys := []int{10, 20, 5, 6, 12, 30, 7, 17, 3, 22, 28, 4}

	fmt.Printf("Inserting keys: %v\n", keys)
	for _, k := range keys {
		btree.Insert(k, fmt.Sprintf("payload_%d", k))
	}

	fmt.Println("\nB-Tree structure:")
	btree.PrintTree()

	fmt.Println("\nIn-order traversal:")
	for _, entry := range btree.InOrder() {
		fmt.Printf("(%d, %s) ", entry.Key, entry.Value)
	}
	fmt.Println()

	if val, found := btree.Search(12); found {
		fmt.Printf("\nSearch for key 12: %s\n", val)
	}
	if _, found := btree.Search(99); !found {
		fmt.Println("Search for key 99: not found")
	}

	fmt.Println("\nDeleting keys 6, 12, 10...")
	btree.Delete(6)
	btree.Delete(12)
	btree.Delete(10)

	fmt.Println("\nB-Tree structure after deletions:")
	btree.PrintTree()

	fmt.Println("\n=== B+ Tree Demo (Douglas Comer, 1979) ===")
	bplus := NewBPlusTree[int, string](3)
	fmt.Printf("Inserting keys: %v\n", keys)
	for _, k := range keys {
		bplus.Insert(k, fmt.Sprintf("rec_%d", k))
	}

	fmt.Println("\nB+ Tree structure (records in leaves):")
	bplus.PrintTree()

	fmt.Println("\nRange query [7, 22]:")
	rangeResults := bplus.RangeSearch(7, 22)
	for _, entry := range rangeResults {
		fmt.Printf("(%d, %s) ", entry.Key, entry.Value)
	}
	fmt.Println()
}
