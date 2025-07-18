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
	InterruptConfirmationChan    chan int
	NewsChannel                  chan dto.SchedulerNew
	LongTermSchedulerNewsChannel chan dto.SchedulerNew
	ReadyProcessQueue            *queue.ProcessQueue
	BlockedProcessQueue          *queue.ProcessQueue
	ExecProcessQueue             *queue.ProcessQueue
	ExitBlockedProcessQueue      *queue.ProcessQueue
}

type StrategyInitialData struct {
	InterruptConfirmationChan chan int
	NewsChannel               chan dto.SchedulerNew
	ReadyProcessQueue         *queue.ProcessQueue
	BlockedProcessQueue       *queue.ProcessQueue
	ExecProcessQueue          *queue.ProcessQueue
	BlockedProcessByIoQueue   map[string]*queue.ProcessQueue
}
