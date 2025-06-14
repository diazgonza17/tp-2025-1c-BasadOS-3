package shorttermscheduler

import (
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"log/slog"
	"strconv"
)

func SjfWithoutRemovalShortTermStrategyFactory() *SjfWithoutRemovalShortTermStrategy {
	alfa, err := strconv.ParseFloat(shared.GetKernelConfig().Alpha, 64)
	if err != nil {
		slog.Error("Invalid alpha value in config: " + shared.GetKernelConfig().Alpha)
		return nil
	}
	return newSjfWithoutRemovalShortTermStrategy(alfa)
}

func newSjfWithoutRemovalShortTermStrategy(estAlfa float64) *SjfWithoutRemovalShortTermStrategy {
	return &SjfWithoutRemovalShortTermStrategy{
		estimationAlfa: estAlfa,
	}
}

type SjfWithoutRemovalShortTermStrategy struct {
	estimationAlfa float64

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

func (sjf *SjfWithoutRemovalShortTermStrategy) buildEstimationMapByPID() map[int]float64 {
	sjf.readyProcessQueue.Mu.Lock()
	defer sjf.readyProcessQueue.Mu.Unlock()

	readyProcessQuantity := sjf.readyProcessQueue.Len()
	estimationMapByPID := make(map[int]float64, readyProcessQuantity)

	for i := 0; i < readyProcessQuantity; i++ {
		actualPCB := sjf.readyProcessQueue.RetrieveByIndex(i)
		lastEstimation := actualPCB.LastExecutionDetails.LastEstDuration
		lastExecution := actualPCB.LastExecutionDetails.LastExecDuration

		actualEstimation := (lastEstimation * (1 - sjf.estimationAlfa)) + (lastExecution * sjf.estimationAlfa)
		estimationMapByPID[actualPCB.PID] = actualEstimation
		actualPCB.LastExecutionDetails.LastEstDuration = actualEstimation
	}

	return estimationMapByPID
}

func (sjf *SjfWithoutRemovalShortTermStrategy) PerformExecProcessOperation() {
	//estimationMapByPID := sjf.buildEstimationMapByPID()
	// TODO: Seguir desde aca
}
