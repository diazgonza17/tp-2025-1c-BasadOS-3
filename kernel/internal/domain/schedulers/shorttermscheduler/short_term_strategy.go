package shorttermscheduler

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
)

type SchedulerShortTermStrategy interface {
	PerformExecProcessOperation() // TODO: Solucionar code smell de herencia rechazada: 'FIFO' y 'SJF sin desalojo' no implementan este metodo
	SetupStrategy(data *StrategyInitialData)
	RetrieveNextProcessToExecute() *entity.PCB
	IsPreemptive() bool
}

type InitialData struct {
	InterruptConfirmationChan  chan int
	InterruptConfirmationQueue *queue.InterruptionConfirmationQueue

	NewsChannel             chan dto.SchedulerNew
	LongTermSchedulerTasks  *queue.SchedulerTaskQueue
	SchedulerTask           *queue.SchedulerTaskQueue
	ReadyProcessQueue       *queue.ProcessQueue
	BlockedProcessQueue     *queue.ProcessQueue
	ExecProcessQueue        *queue.ProcessQueue
	ExitBlockedProcessQueue *queue.ProcessQueue
	BlockedProcessByIoQueue map[string]queue.ProcessQueue
}

type StrategyInitialData struct {
	InterruptConfirmationChan  chan int
	InterruptConfirmationQueue *queue.InterruptionConfirmationQueue

	NewsChannel             chan dto.SchedulerNew
	ReadyProcessQueue       *queue.ProcessQueue
	BlockedProcessQueue     *queue.ProcessQueue
	ExecProcessQueue        *queue.ProcessQueue
	BlockedProcessByIoQueue map[string]queue.ProcessQueue
}
