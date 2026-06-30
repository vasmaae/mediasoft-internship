package binarytree

import "cmp"

type Node[T cmp.Ordered] struct {
	Value T
	Left  *Node[T]
	Right *Node[T]
}

type Tree[T cmp.Ordered] struct {
	root *Node[T]
	len  int
}

func New[T cmp.Ordered]() *Tree[T] {
	return &Tree[T]{}
}

func (t *Tree[T]) Insert(value T) {
	if t.root == nil {
		t.root = &Node[T]{Value: value}
		t.len++
		return
	}

	current := t.root
	for {
		if value < current.Value {
			if current.Left == nil {
				current.Left = &Node[T]{Value: value}
				t.len++
				return
			}
			current = current.Left
			continue
		}

		if current.Right == nil {
			current.Right = &Node[T]{Value: value}
			t.len++
			return
		}
		current = current.Right
	}
}

func (t *Tree[T]) Contains(value T) bool {
	return t.Find(value) != nil
}

func (t *Tree[T]) Find(value T) *Node[T] {
	current := t.root
	for current != nil {
		switch {
		case value == current.Value:
			return current
		case value < current.Value:
			current = current.Left
		default:
			current = current.Right
		}
	}

	return nil
}

func (t *Tree[T]) InOrder() []T {
	values := make([]T, 0, t.len)

	var walk func(node *Node[T])
	walk = func(node *Node[T]) {
		if node == nil {
			return
		}

		walk(node.Left)
		values = append(values, node.Value)
		walk(node.Right)
	}

	walk(t.root)

	return values
}

func (t *Tree[T]) Len() int {
	return t.len
}

func (t *Tree[T]) IsEmpty() bool {
	return t.len == 0
}
