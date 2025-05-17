package queue

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"log/slog"
	"strconv"
	"sync"
)

type IoRequestQueue struct {
	items []*dto.IoRequest
	mu    sync.Mutex
}

func NewIoRequestQueue() *IoRequestQueue {
	return &IoRequestQueue{items: []*dto.IoRequest{}}
}

func (q *IoRequestQueue) FindByPID(pid int) *dto.IoRequest {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i := range q.items {
		if q.items[i].PID == pid {
			return q.items[i]
		}
	}
	return nil
}

func (q *IoRequestQueue) Enqueue(item *dto.IoRequest) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.items = append(q.items, item)
}

func (q *IoRequestQueue) Dequeue(pcb *dto.IoRequest) bool {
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

func (q *IoRequestQueue) Peek() *dto.IoRequest {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.items) == 0 {
		return nil
	}
	return q.items[0]
}

func (q *IoRequestQueue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.items)
}

func (q *IoRequestQueue) PrintQueue() {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i := range q.items {
		slog.Info(
			"Item [ "+strconv.Itoa(i)+" ] ==> ",
			"PID: "+strconv.Itoa(q.items[i].PID),
			"STATUS: "+strconv.Itoa(q.items[i].TimeInMilliseconds),
		)
	}
}
