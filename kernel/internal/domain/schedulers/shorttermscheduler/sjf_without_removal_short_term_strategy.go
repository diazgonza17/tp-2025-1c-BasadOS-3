package shorttermscheduler

import (
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/helpers"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/servicelocator"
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
	sjf.blockedProcessByIoQueue = data.BlockedProcessByIoQueue
}

func (sjf *SjfWithoutRemovalShortTermStrategy) PerformExecProcessOperation() {
	sjf.readyProcessQueue.WaitForItems()
	sjf.estimationHelper.SortQueue(sjf.readyProcessQueue)

	nextProcess := sjf.readyProcessQueue.Peek()
	if nextProcess == nil {
		sjf.readyProcessQueue.Mu.Unlock()
		sjf.readyProcessQueue.ItemReleased()
		return
	}

	serviceLocator := servicelocator.GetServiceLocator()
	cpuRepository := serviceLocator.RetrieveCpuInstance(nextProcess.PID)
	if cpuRepository == nil {
		shared.Logger().Info("There are not cpus available to execute PID: " + strconv.Itoa(nextProcess.PID))
		sjf.newsChannel <- dto.SchedulerNew{
			PID:          nextProcess.PID,
			ActualStatus: nextProcess.Status,
			NewStatus:    enum.ProcessStatusExec,
			Receiver:     enum.SubModuleShortTermScheduler,
		}
		sjf.readyProcessQueue.Mu.Unlock()
		sjf.readyProcessQueue.ItemReleased()
		return
	}

	dispatchProcessRequest := &dto.DispatchProcessRequest{
		PID:                  nextProcess.PID,
		PC:                   nextProcess.PC,
		InstructionsFileName: nextProcess.InstructionsFileName,
	}
	if err := cpuRepository.DispatchProcess(dispatchProcessRequest); err != nil {
		shared.Logger().ScreenLogger().Error("Error dispatching PID: "+strconv.Itoa(nextProcess.PID)+" to cpu: "+cpuRepository.GetID(), "error: "+err.Error())
		sjf.readyProcessQueue.Mu.Unlock()
		sjf.readyProcessQueue.ItemReleased()
		return
	}

	sjf.readyProcessQueue.Dequeue(nextProcess)
	sjf.readyProcessQueue.Mu.Unlock()

	nextProcess.ChangeStatus(enum.ProcessStatusExec)
	sjf.execProcessQueue.Mu.Lock()
	sjf.execProcessQueue.Enqueue(nextProcess)
	sjf.execProcessQueue.Mu.Unlock()

	sjf.execProcessQueue.ItemReleased()
}

// RetrieveNextProcessToExecute It retrieves the best estimated process in ready process queue.
func (sjf *SjfWithoutRemovalShortTermStrategy) RetrieveNextProcessToExecute() *entity.PCB {
	sjf.readyProcessQueue.Mu.Lock()
	defer sjf.readyProcessQueue.Mu.Unlock()

	sjf.estimationHelper.SortQueue(sjf.readyProcessQueue)

	return sjf.readyProcessQueue.Peek()
}
