package shorttermscheduler

import (
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/helpers"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"log/slog"
	"strconv"
)

func SjfWithRemovalShortTermStrategyFactory() *SjfWithRemovalShortTermStrategy {
	alfa, err := strconv.ParseFloat(shared.GetKernelConfig().Alpha, 64)
	if err != nil {
		slog.Error("Invalid alpha value in config: " + shared.GetKernelConfig().Alpha)
		return nil
	}
	estimationHelper := helpers.NewEstimationHelper(alfa)
	return newSjfWithRemovalShortTermStrategy(estimationHelper)
}

func newSjfWithRemovalShortTermStrategy(estimationHelper *helpers.EstimationHelper) *SjfWithRemovalShortTermStrategy {

	return &SjfWithRemovalShortTermStrategy{
		estimationHelper: estimationHelper,
	}
}

type SjfWithRemovalShortTermStrategy struct {
	estimationHelper *helpers.EstimationHelper

	newsChannel chan dto.SchedulerNew

	readyProcessQueue   *queue.ProcessQueue
	blockedProcessQueue *queue.ProcessQueue
	execProcessQueue    *queue.ProcessQueue

	blockedProcessByIoQueue map[string]*queue.ProcessQueue
}

func (sjf *SjfWithRemovalShortTermStrategy) SetupStrategy(data *StrategyInitialData) {
	sjf.newsChannel = data.NewsChannel
	sjf.readyProcessQueue = data.ReadyProcessQueue
	sjf.blockedProcessQueue = data.BlockedProcessQueue
	sjf.execProcessQueue = data.ExecProcessQueue
	sjf.blockedProcessByIoQueue = data.BlockedProcessByIoQueue
}

func (sjf *SjfWithRemovalShortTermStrategy) PerformExecProcessOperation() {
	sjf.readyProcessQueue.WaitForItems()
	sjf.estimationHelper.SortQueue(sjf.readyProcessQueue)

	// 1. Tomar el primero de la cola de ready
	// 2. Tomar uno de los procesos en ejecucion
	// 3. Comparar su ultima estimacion
	// 3.5 En caso que se no se supere la estimacion del proceso en ejecucion --> se sigue
	// 4. Se desaloja el proceso en ejecucion --> llamado al repo de cpu
	// 5. Cuando el cpu conteste exitosamente, despacho el proceso nuevo.
	// 6. El proceso viejo lo cambio a ready y lo encolo en la ready
}
