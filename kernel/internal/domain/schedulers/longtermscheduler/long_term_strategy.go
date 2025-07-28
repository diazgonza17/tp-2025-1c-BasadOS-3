package longtermscheduler

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
)

type SchedulerLongTermStrategy interface {
	StartNewProcess()
	SetupStrategy(data *StrategyInitialData)
}
type InitialData struct {
	// Process Queues
	NewProcessQueue   *queue.ProcessQueue
	ReadyProcessQueue *queue.ProcessQueue
	ExecProcessQueue  *queue.ProcessQueue
	ExitProcessQueue  *queue.ProcessQueue
	SusReadyQueue     *queue.ProcessQueue

	// Channels News
	LongTermSchedulerNews  chan dto.SchedulerNew
	ShortTermSchedulerNews chan dto.SchedulerNew

	// Task queue
	LongTermSchedulerTasks *queue.SchedulerTaskQueue
}
type StrategyInitialData struct {
	NewsChannel            chan dto.SchedulerNew
	NewProcessQueue        *queue.ProcessQueue
	ReadyProcessQueue      *queue.ProcessQueue
	ShortTermSchedulerNews chan dto.SchedulerNew
}
