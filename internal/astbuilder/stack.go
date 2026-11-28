package astbuilder

// Stack is the parser stack of StackListener.
type Stack interface {
	IsNotEmpty() bool
	Length() int
	Last() any
	At(index int) any
	Push(value any)
	Peek(nullValue *NullValue) any
	Pop(nullValue *NullValue) any
	Values() []any
}

type StackImpl struct {
	array []any
}

func NewStackImpl() *StackImpl { return &StackImpl{array: make([]any, 0, 8)} }

func (s *StackImpl) IsNotEmpty() bool { return len(s.array) > 0 }

func (s *StackImpl) Length() int { return len(s.array) }

func (s *StackImpl) Last() any {
	v := s.array[len(s.array)-1]
	if _, ok := v.(*NullValue); ok {
		return nil
	}
	return v
}

func (s *StackImpl) At(index int) any { return s.array[len(s.array)-1-index] }

func (s *StackImpl) Push(value any) { s.array = append(s.array, value) }

func (s *StackImpl) Peek(nullValue *NullValue) any {
	if !s.IsNotEmpty() {
		return nil
	}
	v := s.array[len(s.array)-1]
	nv, ok := v.(*NullValue)
	if !ok {
		return v
	}
	if nullValue == nil || nv == nullValue {
		return nil
	}
	return v
}

func (s *StackImpl) Pop(nullValue *NullValue) any {
	n := len(s.array) - 1
	v := s.array[n]
	s.array[n] = nil
	s.array = s.array[:n]
	nv, ok := v.(*NullValue)
	if !ok {
		return v
	}
	if nullValue == nil || nv == nullValue {
		return nil
	}
	return v
}

func (s *StackImpl) Values() []any { return append([]any(nil), s.array...) }

// take lends slots to a list pop. The caller clears them before the next push.
func (s *StackImpl) take(count int) []any {
	start := len(s.array) - count
	values := s.array[start:]
	s.array = s.array[:start]
	return values
}

// PopList is Stack.popList: null values become the zero value, a
// ParserRecovery makes the whole list null.
func PopList[T any](s Stack, count int, list []T, nullValue *NullValue) []T {
	impl := s.(*StackImpl)
	isParserRecovery := false
	values := impl.take(count)
	defer clear(values)
	for i, value := range values {
		nv, isNull := value.(*NullValue)
		var zero T
		if isNull && nullValue == nil || isNull && nv == nullValue {
			list[i] = zero
		} else if _, ok := value.(*ParserRecovery); ok {
			isParserRecovery = true
		} else {
			list[i] = cast[T](value)
		}
	}
	if isParserRecovery {
		return nil
	}
	return list
}

func PopNonNullableList[T any](s Stack, count int, list []T) []T {
	impl := s.(*StackImpl)
	isParserRecovery := false
	values := impl.take(count)
	defer clear(values)
	for i, value := range values {
		if _, ok := value.(*ParserRecovery); ok {
			isParserRecovery = true
		} else {
			list[i] = cast[T](value)
		}
	}
	if isParserRecovery {
		return nil
	}
	return list
}

func PopNonNullableNewList[T any](s Stack, count int) []T {
	impl := s.(*StackImpl)
	out := make([]T, count)
	values := impl.take(count)
	defer clear(values)
	for i, value := range values {
		out[i] = cast[T](value)
	}
	return out
}
