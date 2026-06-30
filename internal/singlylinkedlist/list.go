package singlylinkedlist

type Node[T comparable] struct {
	Value T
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
	l.head = node
	if l.tail == nil {
		l.tail = node
	}
	l.len++
}

func (l *List[T]) PushBack(value T) {
	node := &Node[T]{Value: value}
	if l.tail == nil {
		l.head = node
		l.tail = node
	} else {
		l.tail.Next = node
		l.tail = node
	}
	l.len++
}

func (l *List[T]) Remove(value T) bool {
	var previous *Node[T]
	current := l.head

	for current != nil {
		if current.Value == value {
			if previous == nil {
				l.head = current.Next
			} else {
				previous.Next = current.Next
			}

			if current == l.tail {
				l.tail = previous
			}

			l.len--
			return true
		}

		previous = current
		current = current.Next
	}

	return false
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

func (l *List[T]) Values() []T {
	values := make([]T, 0, l.len)
	for current := l.head; current != nil; current = current.Next {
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
