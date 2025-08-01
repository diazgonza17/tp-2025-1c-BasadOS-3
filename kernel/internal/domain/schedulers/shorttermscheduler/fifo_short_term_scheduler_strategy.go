package shorttermscheduler

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
)

func FifoShortTermStrategyFactory() *FifoShortTermStrategy {
	return newFifoShortTermStrategy()
}

func newFifoShortTermStrategy() *FifoShortTermStrategy {
	return &FifoShortTermStrategy{}
}

type FifoShortTermStrategy struct {
	newsChannel chan dto.SchedulerNew

	readyProcessQueue   *queue.ProcessQueue
	blockedProcessQueue *queue.ProcessQueue
	execProcessQueue    *queue.ProcessQueue

	blockedProcessByIoQueue map[string]*queue.ProcessQueue
}

func (fifo *FifoShortTermStrategy) SetupStrategy(data *StrategyInitialData) {
	fifo.newsChannel = data.NewsChannel
	fifo.readyProcessQueue = data.ReadyProcessQueue
	fifo.blockedProcessQueue = data.BlockedProcessQueue
	fifo.execProcessQueue = data.ExecProcessQueue
}

func (fifo *FifoShortTermStrategy) IsPreemptive() bool {
	return false
}

func (fifo *FifoShortTermStrategy) PerformExecProcessOperation() {
	return
}

// RetrieveNextProcessToExecute It retrieve the next process in ready process queue
func (fifo *FifoShortTermStrategy) RetrieveNextProcessToExecute() *entity.PCB {
	fifo.readyProcessQueue.Mu.Lock()
	defer fifo.readyProcessQueue.Mu.Unlock()

	return fifo.readyProcessQueue.Peek()
}
