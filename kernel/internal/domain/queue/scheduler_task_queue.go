package queue

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"sync"
)

type SchedulerTaskQueue struct {
	queueName string
	items     []*dto.SchedulerTask
	mu        sync.Mutex
}

func NewSchedulerTaskQueue(queueName string) *SchedulerTaskQueue {
	return &SchedulerTaskQueue{
		items:     []*dto.SchedulerTask{},
		queueName: queueName,
	}
}

func (pq *SchedulerTaskQueue) Enqueue(item *dto.SchedulerTask) {
	pq.items = append(pq.items, item)
}

func (pq *SchedulerTaskQueue) Dequeue(task *dto.SchedulerTask) bool {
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
	if len(pq.items) == 0 {
		return nil
	}
	return pq.items[0]
}

func (pq *SchedulerTaskQueue) Len() int {
	return len(pq.items)
}
