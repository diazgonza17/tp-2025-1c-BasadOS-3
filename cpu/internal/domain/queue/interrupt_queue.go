package queue

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/entity"
	"sync"
)

type InterruptQueue struct {
	items []*entity.Interruption
	mu    *sync.Mutex
}

func NewInterruptQueue() *InterruptQueue {
	items := make([]*entity.Interruption, 0)
	shared.Logger().Info(fmt.Sprintf("## Interrupción Recibida - Llega interrupción al puerto Interrupt"))
	mu := &sync.Mutex{}
	return &InterruptQueue{
		items: items,
		mu:    mu,
	}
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

func (q *InterruptQueue) DequeueFirst() {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) > 0 {
		q.items = q.items[1:]
	}
}
