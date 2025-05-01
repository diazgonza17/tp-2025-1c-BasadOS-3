package queue

import "sync"

// Queue representa una cola genérica.
type Queue[T any] struct {
	items []T
	mu    sync.Mutex
}

// NewQueue crea una nueva instancia de Queue.
func NewQueue[T any]() *Queue[T] {
	return &Queue[T]{items: []T{}}
}

// Enqueue agrega un elemento al final de la cola.
func (q *Queue[T]) Enqueue(item T) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.items = append(q.items, item)
}

// Dequeue elimina y devuelve el primer elemento de la cola.
// Devuelve un booleano para indicar si la operación fue exitosa.
func (q *Queue[T]) Dequeue() (T, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 {
		var zero T
		return zero, false
	}
	item := q.items[0]
	q.items = q.items[1:]
	return item, true
}

// Peek devuelve el primer elemento de la cola sin eliminarlo.
// Devuelve un booleano para indicar si la operación fue exitosa.
func (q *Queue[T]) Peek() (T, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 {
		var zero T
		return zero, false
	}
	return q.items[0], true
}

// Len devuelve la cantidad de elementos en la cola.
func (q *Queue[T]) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.items)
}
