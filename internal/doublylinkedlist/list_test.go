package doublylinkedlist

import (
	"reflect"
	"testing"
)

func TestList(t *testing.T) {
	list := New[int]()
	list.PushBack(2)
	list.PushFront(1)
	list.PushBack(3)

	if got := list.ValuesForward(); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Fatalf("ValuesForward() = %v, want [1 2 3]", got)
	}
	if got := list.ValuesBackward(); !reflect.DeepEqual(got, []int{3, 2, 1}) {
		t.Fatalf("ValuesBackward() = %v, want [3 2 1]", got)
	}
	if !list.Remove(2) {
		t.Fatal("Remove(2) returned false")
	}
	if got := list.ValuesForward(); !reflect.DeepEqual(got, []int{1, 3}) {
		t.Fatalf("ValuesForward() = %v, want [1 3]", got)
	}
}
