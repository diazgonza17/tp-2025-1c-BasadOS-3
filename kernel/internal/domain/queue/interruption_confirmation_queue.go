package queue

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"sync"
)

type InterruptConfirmation struct {
	*dto.PidDto
}

type InterruptionConfirmationQueue struct {
	queueName string
	items     []*InterruptConfirmation
	mu        *sync.Mutex
}

func NewInterruptionConfirmationQueue(queueName string) *InterruptionConfirmationQueue {
	return &InterruptionConfirmationQueue{
		items:     []*InterruptConfirmation{},
		queueName: queueName,
		mu:        &sync.Mutex{},
	}
}

func (confirmationQueue *InterruptionConfirmationQueue) Enqueue(PID int) {
	confirmationQueue.mu.Lock()
	defer confirmationQueue.mu.Unlock()

	item := &InterruptConfirmation{
		&dto.PidDto{PID: PID},
	}

	confirmationQueue.items = append(confirmationQueue.items, item)
}

func (confirmationQueue *InterruptionConfirmationQueue) Dequeue(PID int) bool {
	confirmationQueue.mu.Lock()
	defer confirmationQueue.mu.Unlock()

	if len(confirmationQueue.items) == 0 {
		return false
	}

	for i := range confirmationQueue.items {
		if confirmationQueue.items[i].PID == PID {
			confirmationQueue.items = append(confirmationQueue.items[:i], confirmationQueue.items[i+1:]...)
			return true
		}
	}

	return false
}

func (confirmationQueue *InterruptionConfirmationQueue) Len() int {
	confirmationQueue.mu.Lock()
	defer confirmationQueue.mu.Unlock()

	return len(confirmationQueue.items)
}
