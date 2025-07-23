package queue

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"sync"
)

type SchedulerTaskQueue struct {
	queueName      string
	items          []*dto.SchedulerTask
	AvailableItems chan struct{}
	mu             *sync.Mutex
}

func NewSchedulerTaskQueue(queueName string) *SchedulerTaskQueue {
	return &SchedulerTaskQueue{
		items:          []*dto.SchedulerTask{},
		queueName:      queueName,
		AvailableItems: make(chan struct{}, 1000),
		mu:             &sync.Mutex{},
	}
}

func (pq *SchedulerTaskQueue) ItemReleased() {
	pq.AvailableItems <- struct{}{}
}

func (pq *SchedulerTaskQueue) Enqueue(item *dto.SchedulerTask) {
	pq.mu.Lock()
	defer pq.mu.Unlock()

	pq.items = append(pq.items, item)
	pq.AvailableItems <- struct{}{}
}

func (pq *SchedulerTaskQueue) Dequeue(task *dto.SchedulerTask) bool {
	pq.mu.Lock()
	defer pq.mu.Unlock()

	if len(pq.items) == 0 {
		return false
	}

	for i := range pq.items {
		if pq.items[i].PID == task.PID {
			pq.items = append(pq.items[:i], pq.items[i+1:]...)
			return true
		}
	}

	return false
}

func (pq *SchedulerTaskQueue) Peek() *dto.SchedulerTask {
	pq.mu.Lock()
	defer pq.mu.Unlock()

	if len(pq.items) == 0 {
		return nil
	}
	return pq.items[0]
}

func (pq *SchedulerTaskQueue) Len() int {
	pq.mu.Lock()
	defer pq.mu.Unlock()

	return len(pq.items)
}
