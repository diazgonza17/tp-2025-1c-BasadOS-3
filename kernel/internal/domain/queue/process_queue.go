package queue

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
	"log/slog"
	"strconv"
	"sync"
)

type ProcessQueue struct {
	items []*entity.PCB
	mu    sync.Mutex
}

func NewProcessQueue() *ProcessQueue {
	return &ProcessQueue{items: []*entity.PCB{}}
}

func (q *ProcessQueue) FindByPID(pid int) *entity.PCB {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i := range q.items {
		if q.items[i].PID == pid {
			return q.items[i]
		}
	}
	return nil
}

func (q *ProcessQueue) Enqueue(item *entity.PCB) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.items = append(q.items, item)
}

func (q *ProcessQueue) Dequeue(pcb *entity.PCB) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 {
		return false
	}

	for i := range q.items {
		if q.items[i].PID == pcb.PID {
			q.items = append(q.items[:i], q.items[i+1:]...)
			return true
		}
	}

	return false
}

func (q *ProcessQueue) Peek() *entity.PCB {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 {
		return nil
	}
	return q.items[0]
}

func (q *ProcessQueue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.items)
}

func (q *ProcessQueue) PrintQueue() {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i := range q.items {
		slog.Info(
			"Item [ "+strconv.Itoa(i)+" ] ==> ",
			"PID: "+strconv.Itoa(q.items[i].PID),
			"STATUS: "+q.items[i].Status.String(),
		)
	}
}

func (q *ProcessQueue) RetrieveByIndex(index int) *entity.PCB {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 {
		return nil
	}
	return q.items[index]
}
