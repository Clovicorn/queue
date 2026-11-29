// Package queue provides a generic, thread-unsafe slice-based queue data structure.
package queue

import (
	"reflect"
)

// Queue is a generic FIFO (First-In-First-Out) queue implemented using a slice.
// Use type parameters to specify the element type.
type Queue[T any] struct {
	elements []T
}

// New creates and returns a new empty queue of type T.
// Returns an empty queue ready to use with Push, Pull, and other methods.
func New[T any]() Queue[T] {
	return Queue[T]{}
}

// Push appends the given element to the end of the queue.
func (q *Queue[T]) Push(element T) {
	q.elements = append(q.elements, element)
}

// Pull removes and returns the first element from the queue.
// If the queue is empty, this returns the zero value of type T.
func (q *Queue[T]) Pull() T {
	if len(q.elements) == 0 {
		var zero T
		return zero
	}
	element := q.elements[0]
	q.elements = q.elements[1:]

	return element
}

// Len returns the current number of elements in the queue.
func (q *Queue[T]) Len() int {
	return len(q.elements)
}

// IsEmpty checks whether the queue contains no elements.
func (q *Queue[T]) IsEmpty() bool {
	return len(q.elements) == 0
}

// Peak returns the front element without removing it.
// If the queue is empty, returns the zero value of type T.
func (q *Queue[T]) Peak() T {
	if len(q.elements) == 0 {
		var zero T
		return zero
	}

	return q.elements[0]
}

// Contains checks whether the queue includes an element of the specified value.
// Returns false if the type is not comparable (e.g., slices, maps, structs with uncomparable fields).
func (q *Queue[T]) Contains(element T) bool {
	if !reflect.TypeOf(element).Comparable() {
		return false
	}

	u := reflect.ValueOf(element)

	for _, item := range q.elements {
		v := reflect.ValueOf(item)
		if v.Equal(u) {
			return true
		}
	}

	return false
}
