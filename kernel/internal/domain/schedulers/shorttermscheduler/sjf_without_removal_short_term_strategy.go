package shorttermscheduler

import (
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/helpers"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"strconv"
)

func SjfWithoutRemovalShortTermStrategyFactory() *SjfWithoutRemovalShortTermStrategy {
	alfa, err := strconv.ParseFloat(shared.GetKernelConfig().Alpha, 64)
	if err != nil {
		shared.Logger().ScreenLogger().Error("Invalid alpha value in config: " + shared.GetKernelConfig().Alpha)
		return nil
	}
	estimationHelper := helpers.NewEstimationHelper(alfa)
	return newSjfWithoutRemovalShortTermStrategy(estimationHelper)
}

func newSjfWithoutRemovalShortTermStrategy(estimationHelper *helpers.EstimationHelper) *SjfWithoutRemovalShortTermStrategy {
	return &SjfWithoutRemovalShortTermStrategy{
		estimationHelper: estimationHelper,
	}
}

type SjfWithoutRemovalShortTermStrategy struct {
	estimationHelper *helpers.EstimationHelper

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
}

func (sjf *SjfWithoutRemovalShortTermStrategy) IsPreemptive() bool {
	return false
}

func (sjf *SjfWithoutRemovalShortTermStrategy) PerformExecProcessOperation() {
	return
}

// RetrieveNextProcessToExecute It retrieves the best estimated process in ready process queue.
func (sjf *SjfWithoutRemovalShortTermStrategy) RetrieveNextProcessToExecute() *entity.PCB {
	sjf.readyProcessQueue.Mu.Lock()
	defer sjf.readyProcessQueue.Mu.Unlock()

	sjf.estimationHelper.SortQueue(sjf.readyProcessQueue)

	return sjf.readyProcessQueue.Peek()
}
