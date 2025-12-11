package slices

import (
	"errors"
	"sort"
	"sync"
)

type SlicesError struct {
	msg  string
	code int
	data any
	err  error
}

func (err *SlicesError) Error() string {
	return err.msg
}

func Error2SlicesError(err error) *SlicesError {
	var sErr SlicesError
	if errors.As(err, &sErr) {
		return &sErr
	}
	return nil
}

func (err *SlicesError) Message() string {
	return err.msg
}
func (err *SlicesError) Code() int {
	return err.code
}
func (err *SlicesError) Data() any {
	return err.data
}
func (err *SlicesError) Err() error {
	return err.err
}

type Slice[T any] struct {
	slice             []T
	maxLen            int64
	lock              *sync.Mutex
	onSliceFull       func(*Slice[T])
	sliceFullCallLock *sync.Mutex
}

func NewSlice[T any](maxLen int64) *Slice[T] {
	return &Slice[T]{
		slice:             make([]T, 0),
		maxLen:            maxLen,
		lock:              &sync.Mutex{},
		sliceFullCallLock: &sync.Mutex{},
	}
}

func (s *Slice[T]) ResetFullCallLock() *Slice[T] {
	s.sliceFullCallLock.Lock()
	defer s.sliceFullCallLock.Unlock()
	return s
}

func (s *Slice[T]) SetOnSliceFull(onSliceFull func(*Slice[T])) *Slice[T] {
	s.lock.Lock()
	defer s.lock.Unlock()
	s.onSliceFull = onSliceFull
	return s
}

func (s *Slice[T]) Append(item ...T) (*Slice[T], error) {
	s.lock.Lock()
	defer s.lock.Unlock()
	if s.maxLen > 0 {
		if int64(len(s.slice)+len(item)) > s.maxLen {
			if s.sliceFullCallLock.TryLock() {
				s.lock.Unlock()
				s.onSliceFull(s)
				s.lock.Lock()
			}
			return s, &SlicesError{
				code: 1,
				msg:  "slice is full",
				data: map[string]any{
					"max_len":           s.maxLen,
					"before_append_len": len(s.slice),
					"append_len":        len(item),
					"after_append_len":  len(s.slice) + len(item),
				},
			}
		}
	}
	s.slice = append(s.slice, item...)
	if s.maxLen > 0 && int64(len(s.slice)) >= s.maxLen {
		if s.onSliceFull != nil {
			if s.sliceFullCallLock.TryLock() {
				s.lock.Unlock()
				s.onSliceFull(s)
				s.lock.Lock()
			}
		}
	}
	return s, nil
}

func (s *Slice[T]) Reset(slice []T) (*Slice[T], error) {
	s.lock.Lock()
	defer s.lock.Unlock()
	s.slice = make([]T, 0)
	if slice != nil {
		if s.maxLen > 0 && int64(len(slice)) > s.maxLen {
			if s.onSliceFull != nil {
				if s.sliceFullCallLock.TryLock() {
					s.onSliceFull(s)
				}
			}
			return s, &SlicesError{
				code: 1,
				msg:  "slice is full",
				data: map[string]any{
					"max_len":   s.maxLen,
					"reset_len": len(slice),
				},
			}
		}
		s.slice = slice
	}
	s.sliceFullCallLock.TryLock()
	s.sliceFullCallLock.Unlock()
	return s, nil
}

func (s *Slice[T]) Get() []T {
	s.lock.Lock()
	defer s.lock.Unlock()
	return s.slice
}

func (s *Slice[T]) GetByIndex(index int) T {
	s.lock.Lock()
	defer s.lock.Unlock()
	if index < 0 || index >= len(s.slice) {
		var zero T
		return zero
	}
	return s.slice[index]
}

// Range 客供 for range 遍历的迭代器
func (s *Slice[T]) Range() <-chan T {
	s.lock.Lock()
	defer s.lock.Unlock()
	ch := make(chan T)
	go func() {
		for _, item := range s.slice {
			ch <- item
		}
		close(ch)
	}()
	return ch
}

func (s *Slice[T]) Len() int {
	s.lock.Lock()
	defer s.lock.Unlock()
	return len(s.slice)
}

func (s *Slice[T]) Set(index int, item T) *Slice[T] {
	s.lock.Lock()
	defer s.lock.Unlock()
	if index >= 0 && index < len(s.slice) {
		s.slice[index] = item
	}
	s.sliceFullCallLock.TryLock()
	s.sliceFullCallLock.Unlock()
	return s
}

func (s *Slice[T]) Slice(start, end int) *Slice[T] {
	s.lock.Lock()
	defer s.lock.Unlock()
	if start < 0 {
		start = 0
	}
	if end > len(s.slice) {
		end = len(s.slice)
	}
	if start > end {
		start = end
	}
	newS, _ := NewSlice[T](int64(end - start)).Append(s.slice[start:end]...)
	return newS
}

func (s *Slice[T]) SliceFrom(start int) *Slice[T] {
	s.lock.Lock()
	defer s.lock.Unlock()
	if start < 0 {
		start = 0
	}
	if start > len(s.slice) {
		start = len(s.slice)
	}
	newS, _ := NewSlice[T](int64(len(s.slice) - start)).Append(s.slice[start:]...)
	return newS
}

func (s *Slice[T]) SliceTo(end int) *Slice[T] {
	s.lock.Lock()
	defer s.lock.Unlock()
	if end < 0 {
		end = 0
	}
	if end > len(s.slice) {
		end = len(s.slice)
	}
	newS, _ := NewSlice[T](int64(end)).Append(s.slice[:end]...)
	return newS
}

func (s *Slice[T]) SortBy(less func(i, j int) bool) *Slice[T] {
	s.lock.Lock()
	defer s.lock.Unlock()
	sort.Slice(s.slice, less)
	return s
}
