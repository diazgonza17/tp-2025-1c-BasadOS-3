package queue

import (
	"fmt"
	"sync"

	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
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
	shared.Logger().ScreenLogger().Debug(fmt.Sprintf("Task enqueued in %s: PID=%d, Status=%v->%v, QueueSize=%d",
		taskQueue.queueName, item.PID, item.ActualStatus, item.NewStatus, len(taskQueue.items)))
	taskQueue.ItemReleased()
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

// DequeueFirst atomically retrieves and removes the first item from the queue
func (taskQueue *SchedulerTaskQueue) DequeueFirst() *dto.SchedulerTask {
	taskQueue.mu.Lock()
	defer taskQueue.mu.Unlock()

	if len(taskQueue.items) == 0 {
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("No items to dequeue from %s", taskQueue.queueName))
		return nil
	}

	firstItem := taskQueue.items[0]
	taskQueue.items = taskQueue.items[1:]
	shared.Logger().ScreenLogger().Debug(fmt.Sprintf("Task dequeued from %s: PID=%d, Status=%v->%v, RemainingQueueSize=%d",
		taskQueue.queueName, firstItem.PID, firstItem.ActualStatus, firstItem.NewStatus, len(taskQueue.items)))
	return firstItem
}
