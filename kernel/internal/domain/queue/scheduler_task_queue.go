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

func (taskQueue *SchedulerTaskQueue) ItemReleased() {
	taskQueue.AvailableItems <- struct{}{}
}

func (taskQueue *SchedulerTaskQueue) Enqueue(item *dto.SchedulerTask) {
	taskQueue.mu.Lock()
	defer taskQueue.mu.Unlock()

	taskQueue.items = append(taskQueue.items, item)
	taskQueue.AvailableItems <- struct{}{}
}

func (taskQueue *SchedulerTaskQueue) Dequeue(task *dto.SchedulerTask) bool {
	taskQueue.mu.Lock()
	defer taskQueue.mu.Unlock()

	if len(taskQueue.items) == 0 {
		return false
	}

	for i := range taskQueue.items {
		if taskQueue.items[i].PID == task.PID {
			taskQueue.items = append(taskQueue.items[:i], taskQueue.items[i+1:]...)
			return true
		}
	}

	return false
}

func (taskQueue *SchedulerTaskQueue) Peek() *dto.SchedulerTask {
	taskQueue.mu.Lock()
	defer taskQueue.mu.Unlock()

	if len(taskQueue.items) == 0 {
		return nil
	}
	return taskQueue.items[0]
}

func (taskQueue *SchedulerTaskQueue) Len() int {
	taskQueue.mu.Lock()
	defer taskQueue.mu.Unlock()

	return len(taskQueue.items)
}

func (taskQueue *SchedulerTaskQueue) CloseChannel() {
	close(taskQueue.AvailableItems)
}
