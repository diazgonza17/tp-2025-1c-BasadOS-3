package queue

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
	"log/slog"
	"strconv"
	"sync"
)

type ProcessQueue struct {
	availableItemsChannel chan struct{}
	queueName             string
	items                 []*entity.PCB
	Mu                    sync.Mutex
}

func NewProcessQueue(queueName string) *ProcessQueue {
	return &ProcessQueue{
		availableItemsChannel: make(chan struct{}, 10),
		items:                 []*entity.PCB{},
		queueName:             queueName,
	}
}

func (pq *ProcessQueue) WaitForItems() {
	for range pq.availableItemsChannel {
		slog.Debug("item taken from queue: " + pq.queueName)
		pq.Mu.Lock()
		return
	}
}

func (pq *ProcessQueue) ItemReleased() {
	go func() {
		slog.Debug("item released from queue: " + pq.queueName)
		pq.availableItemsChannel <- struct{}{}
	}()
}

func (pq *ProcessQueue) CloseChannel() {
	close(pq.availableItemsChannel)
}

func (pq *ProcessQueue) FindByPID(pid int) *entity.PCB {
	for i := range pq.items {
		if pq.items[i].PID == pid {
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

func (pq *ProcessQueue) InsertByIndex(pcb *entity.PCB, index int) {
	if index < 0 || index > len(pq.items) {
		return
	}

	pq.items = append(pq.items, nil)
	copy(pq.items[index+1:], pq.items[index:])
	pq.items[index] = pcb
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

func (pq *ProcessQueue) RetrieveSmallerPCB() *entity.PCB {
	if len(pq.items) == 0 {
		return nil
	}

	minIdx := 0
	for i := 1; i < len(pq.items); i++ {
		if pq.items[i].Size < pq.items[minIdx].Size {
			minIdx = i
		}
	}

	return pq.items[minIdx]
}
