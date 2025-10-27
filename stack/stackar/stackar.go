package stackar

const (
	EmptyTOS     = -1
	MinStackSize = 5
)

type Stackar[T comparable] struct {
	TopOfStack int
	Array      []T
}

func (s *Stackar[T]) IsEmpty() bool {
	return s.TopOfStack == EmptyTOS
}

func New[T comparable](values ...T) *Stackar[T] {
	s := &Stackar[T]{}
	s.MakeEmpty()

	for _, v := range values {
		s.Push(v)
	}

	return s
}

func (s *Stackar[T]) MakeEmpty() {
	s.TopOfStack = EmptyTOS
}

func (s *Stackar[T]) Push(x T) {
	s.TopOfStack++
	s.Array = append(s.Array, x)
}

func (s *Stackar[T]) Top() (T, bool) {
	if !s.IsEmpty() {
		return s.Array[s.TopOfStack], true
	}
	var t T
	return t, false
}

func (s *Stackar[T]) Pop() (T, bool) {
	if s.IsEmpty() {
		var t T
		return t, false
	} else {
		e := s.Array[s.TopOfStack]
		s.TopOfStack--
		return e, true
	}
}
