package queuear

type Queuear[T comparable] struct {
	front int
	rear  int
	size  int
	array []T
}

func (q *Queuear[T]) IsEmpty() bool {
	return q.size == 0
}

func New[T comparable](values ...T) *Queuear[T] {
	s := &Queuear[T]{}
	s.MakeEmpty()

	for _, v := range values {
		s.Enqueue(v)
	}

	return s
}

func (q *Queuear[T]) MakeEmpty() {
	q.size = 0
	q.front = 0
	q.rear = 0
}

func (q *Queuear[T]) Succ(p int) int {
	p++
	return p
}

func (q *Queuear[T]) Front() (T, bool) {
	if !q.IsEmpty() {
		return q.array[q.front], true
	}
	var t T
	return t, false
}

func (q *Queuear[T]) Dequeue() (T, bool) {
	if q.IsEmpty() {
		var t T
		return t, false
	} else {
		front, ok := q.Front()
		q.size--
		q.front = q.Succ(q.front)
		return front, ok
	}
}

func (q *Queuear[T]) Enqueue(x T) {
	q.size++
	q.rear = q.Succ(q.rear)
	q.array = append(q.array, x)
}
