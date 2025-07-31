package longtermscheduler

import (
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

	// Task queue
	LongTermSchedulerTasks *queue.SchedulerTaskQueue
}
type StrategyInitialData struct {
	NewProcessQueue    *queue.ProcessQueue
	ReadyProcessQueue  *queue.ProcessQueue
	ShortTermTaskQueue *queue.SchedulerTaskQueue
	LongTermTaskQueue  *queue.SchedulerTaskQueue
}
