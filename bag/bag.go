package bag

type Node[T comparable] struct {
	Val  T
	next *Node[T]
}

type Bag[T comparable] struct {
	first *Node[T]
	n     int
}

func (b *Bag[T]) IsEmpty() bool {
	return b.first == nil
}

func (b *Bag[T]) Add(x T) {
	first := b.first
	item := &Node[T]{x, first}
	b.first = item
	b.n++
}

func (b *Bag[T]) Size() int {
	return b.n
}

func New[T comparable](values ...T) *Bag[T] {
	b := &Bag[T]{}

	for _, v := range values {
		b.Add(v)
	}

	return b
}

func (b *Bag[T]) Iterator() Iterator[T] {
	return Iterator[T]{current: b.first}
}

type Iterator[T comparable] struct {
	current *Node[T]
}

func (it *Iterator[T]) HasNext() bool {
	return it.current != nil
}

func (it *Iterator[T]) Next() *Node[T] {
	first := it.current
	it.current = it.current.next
	return first
}

func (it *Iterator[T]) Val() T {
	return it.current.Val
}
