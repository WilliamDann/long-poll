package main

import "sync"

type CapStore[T any] struct {
	items    []T
	lock     *sync.RWMutex
	capacity int
}

func NewCapStore[T any](cap int) *CapStore[T] {
	return &CapStore[T]{
		items:    make([]T, 0, cap),
		lock:     new(sync.RWMutex),
		capacity: cap,
	}
}

func (q *CapStore[T]) Add(item T) {
	q.lock.Lock()
	defer q.lock.Unlock()

	// TODO copy to new array for GC
	q.items = append(q.items, item)
	if len(q.items) >= q.capacity {
		q.items = q.items[len(q.items)-q.capacity:]
	}
}

func (q *CapStore[T]) Copy() []T {
	q.lock.RLock()
	defer q.lock.RUnlock()

	copied := make([]T, len(q.items))
	copy(copied, q.items)

	return copied
}
