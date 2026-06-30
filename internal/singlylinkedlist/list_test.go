package singlylinkedlist

import (
	"reflect"
	"testing"
)

func TestList(t *testing.T) {
	list := New[int]()
	list.PushBack(2)
	list.PushFront(1)
	list.PushBack(3)

	if got := list.Values(); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Fatalf("Values() = %v, want [1 2 3]", got)
	}
	if !list.Remove(2) {
		t.Fatal("Remove(2) returned false")
	}
	if got := list.Values(); !reflect.DeepEqual(got, []int{1, 3}) {
		t.Fatalf("Values() = %v, want [1 3]", got)
	}
}
