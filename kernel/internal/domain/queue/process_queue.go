package queue

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
	"log/slog"
	"strconv"
	"sync"
)

type ProcessQueue struct {
	items                 []*entity.PCB
	Mu                    sync.Mutex
	availableItemsChannel chan struct{}
}

func NewProcessQueue() *ProcessQueue {
	return &ProcessQueue{
		items:                 []*entity.PCB{},
		availableItemsChannel: make(chan struct{}),
	}
}

func (pq *ProcessQueue) WaitForItems() {
	for range pq.availableItemsChannel {
		pq.Mu.Lock()
		return
	}
}

func (pq *ProcessQueue) ItemReleased() {
	pq.availableItemsChannel <- struct{}{}
}

func (pq *ProcessQueue) CloseChannel() {
	close(pq.availableItemsChannel)
}

func (pq *ProcessQueue) FindByPID(pid int) *entity.PCB {
	for i := range pq.items {
		if pq.items[i].PID == pid {
			//pq.Dequeue(pq.items[i])
			return pq.items[i]
		}
	}
	return nil
}

func (pq *ProcessQueue) Enqueue(item *entity.PCB) {
	pq.items = append(pq.items, item)
}

func (pq *ProcessQueue) Dequeue(pcb *entity.PCB) bool {
	if len(pq.items) == 0 {
		return false
	}

	for i := range pq.items {
		if pq.items[i].PID == pcb.PID {
			pq.items = append(pq.items[:i], pq.items[i+1:]...)
			return true
		}
	}

	return false
}

func (pq *ProcessQueue) Peek() *entity.PCB {
	if len(pq.items) == 0 {
		return nil
	}
	return pq.items[0]
}

func (pq *ProcessQueue) Len() int {
	return len(pq.items)
}

func (pq *ProcessQueue) PrintQueue() {
	for i := range pq.items {
		slog.Info(
			"Item [ "+strconv.Itoa(i)+" ] ==> ",
			"PID: "+strconv.Itoa(pq.items[i].PID),
			"STATUS: "+pq.items[i].Status.String(),
		)
	}
}

func (pq *ProcessQueue) RetrieveByIndex(index int) *entity.PCB {
	if len(pq.items) == 0 {
		return nil
	}
	return pq.items[index]
}
