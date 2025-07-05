package shorttermscheduler

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
)

type SchedulerShortTermStrategy interface {
	PerformExecProcessOperation()
	SetupStrategy(data *StrategyInitialData)
}

type InitialData struct {
	NewsChannel chan dto.SchedulerNew

	ReadyProcessQueue         *queue.ProcessQueue
	BlockedProcessQueue       *queue.ProcessQueue
	ExecProcessQueue          *queue.ProcessQueue
	ExitBlockedProcessQueue   *queue.ProcessQueue
	InterruptConfirmationChan chan int
}

type StrategyInitialData struct {
	InterruptConfirmationChan chan int
	NewsChannel               chan dto.SchedulerNew
	ReadyProcessQueue         *queue.ProcessQueue
	BlockedProcessQueue       *queue.ProcessQueue
	ExecProcessQueue          *queue.ProcessQueue
	BlockedProcessByIoQueue   map[string]*queue.ProcessQueue
}
