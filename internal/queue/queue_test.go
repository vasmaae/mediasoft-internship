package queue

import "testing"

func TestQueue(t *testing.T) {
	q := New[int]()
	q.Enqueue(1)
	q.Enqueue(2)

	if got, ok := q.Peek(); !ok || got != 1 {
		t.Fatalf("Peek() = %d, %t; want 1, true", got, ok)
	}

	if got, ok := q.Dequeue(); !ok || got != 1 {
		t.Fatalf("Dequeue() = %d, %t; want 1, true", got, ok)
	}
	if got, ok := q.Dequeue(); !ok || got != 2 {
		t.Fatalf("Dequeue() = %d, %t; want 2, true", got, ok)
	}
	if _, ok := q.Dequeue(); ok {
		t.Fatal("Dequeue() on empty queue returned ok")
	}
}
