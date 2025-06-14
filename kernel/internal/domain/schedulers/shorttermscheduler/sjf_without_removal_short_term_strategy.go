package shorttermscheduler

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
)

func SjfWithoutRemovalShortTermStrategyFactory() *SjfWithoutRemovalShortTermStrategy {
	return newSjfWithoutRemovalShortTermStrategy()
}

func newSjfWithoutRemovalShortTermStrategy() *SjfWithoutRemovalShortTermStrategy {
	return &SjfWithoutRemovalShortTermStrategy{}
}

type SjfWithoutRemovalShortTermStrategy struct {
	newsChannel chan dto.SchedulerNew

	readyProcessQueue   *queue.ProcessQueue
	blockedProcessQueue *queue.ProcessQueue
	execProcessQueue    *queue.ProcessQueue

	blockedProcessByIoQueue map[string]*queue.ProcessQueue
}

func (sjf *SjfWithoutRemovalShortTermStrategy) SetupStrategy(data *StrategyInitialData) {
	sjf.newsChannel = data.NewsChannel
	sjf.readyProcessQueue = data.ReadyProcessQueue
	sjf.blockedProcessQueue = data.BlockedProcessQueue
	sjf.execProcessQueue = data.ExecProcessQueue
	sjf.blockedProcessByIoQueue = data.BlockedProcessByIoQueue
}

func (sjf *SjfWithoutRemovalShortTermStrategy) PerformExecProcessOperation() {
	sjf.readyProcessQueue.WaitForItems()
	// TODO: Completar
}
func (sjf *SjfWithoutRemovalShortTermStrategy) PerformIoRequest(ioRequest *dto.IoRequest) {}
func (sjf *SjfWithoutRemovalShortTermStrategy) UnblockProcess(PID int)                    {}
