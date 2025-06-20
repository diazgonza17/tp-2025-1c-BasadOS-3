package queue

import (
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/entity"
	"sync"
)

type InterruptQueue struct {
	items []*entity.Interruption
	mu    sync.Mutex
}

func NewInterruptQueue() *InterruptQueue {
	return &InterruptQueue{}
}

func (q *InterruptQueue) Enqueue(item *entity.Interruption) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.items = append(q.items, item)
}

func (q *InterruptQueue) Peek() *entity.Interruption {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 {
		return nil
	}
	return q.items[0]
}
