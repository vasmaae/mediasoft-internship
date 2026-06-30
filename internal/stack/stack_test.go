package stack

import "testing"

func TestStack(t *testing.T) {
	s := New[int]()
	s.Push(1)
	s.Push(2)

	if got, ok := s.Peek(); !ok || got != 2 {
		t.Fatalf("Peek() = %d, %t; want 2, true", got, ok)
	}

	if got, ok := s.Pop(); !ok || got != 2 {
		t.Fatalf("Pop() = %d, %t; want 2, true", got, ok)
	}
	if got, ok := s.Pop(); !ok || got != 1 {
		t.Fatalf("Pop() = %d, %t; want 1, true", got, ok)
	}
	if _, ok := s.Pop(); ok {
		t.Fatal("Pop() on empty stack returned ok")
	}
}
