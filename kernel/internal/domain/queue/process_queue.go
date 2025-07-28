package queue

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
	"sync"
)

type ProcessQueue struct {
	AvailableItemsChannel chan struct{}
	queueName             string
	items                 []*entity.PCB
	Mu                    sync.Mutex
}

func NewProcessQueue(queueName string) *ProcessQueue {
	return &ProcessQueue{
		AvailableItemsChannel: make(chan struct{}, defaultItemsMessageInChannel),
		items:                 []*entity.PCB{},
		queueName:             queueName,
	}
}

func (pq *ProcessQueue) WaitForItems() {
	select {
	case <-pq.AvailableItemsChannel:
		pq.Mu.Lock()
		return
	}
}

func (pq *ProcessQueue) ItemReleased() {
	go func() {
		pq.AvailableItemsChannel <- struct{}{}
	}()
}

func (pq *ProcessQueue) CloseChannel() {
	close(pq.AvailableItemsChannel)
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
	shared.Logger().ScreenLogger().Debug("Showing queue: " + pq.queueName)
	for i := range pq.items {
		shared.Logger().ScreenLogger().Debug(fmt.Sprintf("==> PID: %d STATUS: %s PC: %d", pq.items[i].PID, pq.items[i].Status.String(), pq.items[i].PC))
	}
}

func (pq *ProcessQueue) RetrieveByIndex(index int) *entity.PCB {
	if len(pq.items) == 0 {
		return nil
	}
	if index < 0 || index >= len(pq.items) {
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

func (pq *ProcessQueue) RetrieveItemsMap() map[int]string {
	result := make(map[int]string)
	for _, pcb := range pq.items {
		result[pcb.PID] = fmt.Sprintf("PID: %d, PC: %d, STATUS: %s", pcb.PID, pcb.PC, pcb.Status.String())
	}
	return result
}

func (pq *ProcessQueue) RetrieveItems() []*entity.PCB {
	return pq.items
}
