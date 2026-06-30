package binarytree

import (
	"reflect"
	"testing"
)

func TestTree(t *testing.T) {
	tree := New[int]()
	for _, value := range []int{5, 3, 7, 4, 1} {
		tree.Insert(value)
	}

	if !tree.Contains(4) {
		t.Fatal("Contains(4) returned false")
	}
	if tree.Contains(9) {
		t.Fatal("Contains(9) returned true")
	}
	if got := tree.InOrder(); !reflect.DeepEqual(got, []int{1, 3, 4, 5, 7}) {
		t.Fatalf("InOrder() = %v, want [1 3 4 5 7]", got)
	}
}
