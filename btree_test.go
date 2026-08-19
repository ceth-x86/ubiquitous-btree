package main

import (
	"math/rand"
	"reflect"
	"sort"
	"testing"
)

func TestBTreeInsertAndSearch(t *testing.T) {
	bt := NewBTree[int, string](2)
	keys := []int{10, 20, 5, 6, 12, 30, 7, 17, 3, 22, 28, 4}

	for _, k := range keys {
		bt.Insert(k, "val")
	}

	for _, k := range keys {
		val, found := bt.Search(k)
		if !found || val != "val" {
			t.Errorf("expected to find key %d with value 'val', got found=%v, val=%v", k, found, val)
		}
	}

	if _, found := bt.Search(999); found {
		t.Errorf("expected 999 to not be found")
	}
}

func TestBTreeInOrder(t *testing.T) {
	bt := NewBTree[int, int](3)
	keys := []int{15, 3, 8, 20, 1, 9, 25, 12, 18, 5, 2, 7}

	for _, k := range keys {
		bt.Insert(k, k*10)
	}

	entries := bt.InOrder()
	var extractedKeys []int
	for _, e := range entries {
		extractedKeys = append(extractedKeys, e.Key)
	}

	expectedKeys := make([]int, len(keys))
	copy(expectedKeys, keys)
	sort.Ints(expectedKeys)

	if !reflect.DeepEqual(extractedKeys, expectedKeys) {
		t.Errorf("expected in-order %v, got %v", expectedKeys, extractedKeys)
	}
}

func TestBTreeDeletion(t *testing.T) {
	bt := NewBTree[int, int](2)
	var keys []int
	for i := 1; i <= 30; i++ {
		keys = append(keys, i)
		bt.Insert(i, i*10)
	}

	toDelete := []int{5, 10, 15, 20, 1, 30, 18, 7}
	for _, k := range toDelete {
		if !bt.Delete(k) {
			t.Fatalf("expected key %d to be deleted successfully", k)
		}
		if _, found := bt.Search(k); found {
			t.Fatalf("key %d should have been deleted", k)
		}
	}

	for _, k := range keys {
		shouldExist := true
		for _, d := range toDelete {
			if k == d {
				shouldExist = false
				break
			}
		}
		val, found := bt.Search(k)
		if shouldExist {
			if !found || val != k*10 {
				t.Fatalf("key %d should exist with val %d, got found=%v, val=%d", k, k*10, found, val)
			}
		} else {
			if found {
				t.Fatalf("key %d should not exist", k)
			}
		}
	}

	if bt.Delete(999) {
		t.Errorf("expected Delete(999) to return false")
	}
}

func TestBTreeRandomized(t *testing.T) {
	bt := NewBTree[int, int](3)
	r := rand.New(rand.NewSource(42))
	n := 1000
	inserted := make(map[int]int)

	for i := 0; i < n; i++ {
		k := r.Intn(10000)
		v := k * 2
		inserted[k] = v
		bt.Insert(k, v)
	}

	for k, v := range inserted {
		got, found := bt.Search(k)
		if !found || got != v {
			t.Fatalf("key %d: expected %d, got %d (found=%v)", k, v, got, found)
		}
	}
}

func TestBPlusTreeInsertSearchRange(t *testing.T) {
	bpt := NewBPlusTree[int, string](4)
	keys := []int{10, 20, 5, 6, 12, 30, 7, 17, 3, 22, 28, 4}

	for _, k := range keys {
		bpt.Insert(k, "item")
	}

	for _, k := range keys {
		val, found := bpt.Search(k)
		if !found || val != "item" {
			t.Errorf("expected key %d with val 'item', got found=%v, val=%v", k, found, val)
		}
	}

	rangeRes := bpt.RangeSearch(7, 20)
	var rangeKeys []int
	for _, e := range rangeRes {
		rangeKeys = append(rangeKeys, e.Key)
	}

	expectedRange := []int{7, 10, 12, 17, 20}
	if !reflect.DeepEqual(rangeKeys, expectedRange) {
		t.Errorf("expected range keys %v, got %v", expectedRange, rangeKeys)
	}
}
