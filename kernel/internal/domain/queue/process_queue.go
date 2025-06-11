package queue

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
	"log/slog"
	"sort"
	"strconv"
	"sync"
)

type ProcessQueue struct {
	items []*entity.PCB
	Mu    sync.Mutex
}

func NewProcessQueue() *ProcessQueue {
	return &ProcessQueue{items: []*entity.PCB{}}
}

func (q *ProcessQueue) FindByPID(pid int) *entity.PCB {
	q.Mu.Lock()
	defer q.Mu.Unlock()
	for i := range q.items {
		if q.items[i].PID == pid {
			return q.items[i]
		}
	}
	return nil
}

func (q *ProcessQueue) Enqueue(item *entity.PCB) {
	q.Mu.Lock()
	defer q.Mu.Unlock()
	q.items = append(q.items, item)
}

func (q *ProcessQueue) Dequeue(pcb *entity.PCB) bool {
	q.Mu.Lock()
	defer q.Mu.Unlock()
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
	q.Mu.Lock()
	defer q.Mu.Unlock()
	if len(q.items) == 0 {
		return nil
	}
	return q.items[0]
}

func (q *ProcessQueue) Len() int {
	q.Mu.Lock()
	defer q.Mu.Unlock()
	return len(q.items)
}

func (q *ProcessQueue) PrintQueue() {
	q.Mu.Lock()
	defer q.Mu.Unlock()
	for i := range q.items {
		slog.Info(
			"Item [ "+strconv.Itoa(i)+" ] ==> ",
			"PID: "+strconv.Itoa(q.items[i].PID),
			"STATUS: "+q.items[i].Status.String(),
		)
	}
}

func (q *ProcessQueue) RetrieveByIndex(index int) *entity.PCB {
	q.Mu.Lock()
	defer q.Mu.Unlock()
	if len(q.items) == 0 {
		return nil
	}
	return q.items[index]
}

func (q *ProcessQueue) SortBySize() {
	q.Mu.Lock()
	defer q.Mu.Unlock()
	sort.Slice(q.items, func(i, j int) bool {
		return q.items[i].Size < q.items[j].Size
	})
}
