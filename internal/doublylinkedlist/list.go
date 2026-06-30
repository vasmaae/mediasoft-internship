package doublylinkedlist

type Node[T comparable] struct {
	Value T
	Prev  *Node[T]
	Next  *Node[T]
}

type List[T comparable] struct {
	head *Node[T]
	tail *Node[T]
	len  int
}

func New[T comparable]() *List[T] {
	return &List[T]{}
}

func (l *List[T]) PushFront(value T) {
	node := &Node[T]{Value: value, Next: l.head}
	if l.head != nil {
		l.head.Prev = node
	}
	l.head = node
	if l.tail == nil {
		l.tail = node
	}
	l.len++
}

func (l *List[T]) PushBack(value T) {
	node := &Node[T]{Value: value, Prev: l.tail}
	if l.tail != nil {
		l.tail.Next = node
	}
	l.tail = node
	if l.head == nil {
		l.head = node
	}
	l.len++
}

func (l *List[T]) Remove(value T) bool {
	node := l.Find(value)
	if node == nil {
		return false
	}

	if node.Prev != nil {
		node.Prev.Next = node.Next
	} else {
		l.head = node.Next
	}

	if node.Next != nil {
		node.Next.Prev = node.Prev
	} else {
		l.tail = node.Prev
	}

	l.len--
	return true
}

func (l *List[T]) Contains(value T) bool {
	return l.Find(value) != nil
}

func (l *List[T]) Find(value T) *Node[T] {
	for current := l.head; current != nil; current = current.Next {
		if current.Value == value {
			return current
		}
	}

	return nil
}

func (l *List[T]) ValuesForward() []T {
	values := make([]T, 0, l.len)
	for current := l.head; current != nil; current = current.Next {
		values = append(values, current.Value)
	}

	return values
}

func (l *List[T]) ValuesBackward() []T {
	values := make([]T, 0, l.len)
	for current := l.tail; current != nil; current = current.Prev {
		values = append(values, current.Value)
	}

	return values
}

func (l *List[T]) Len() int {
	return l.len
}

func (l *List[T]) IsEmpty() bool {
	return l.len == 0
}
