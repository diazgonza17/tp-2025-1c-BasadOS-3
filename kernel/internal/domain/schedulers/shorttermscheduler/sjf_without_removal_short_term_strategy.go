package shorttermscheduler

import (
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/servicelocator"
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

func (sjf *SjfWithoutRemovalShortTermStrategy) buildPcbEstimation(pcb *entity.PCB) float64 {

	lastEstimation := pcb.LastExecutionDetails.LastEstDuration
	lastExecution := pcb.LastExecutionDetails.LastExecDuration

	actualEstimation := (lastEstimation * (1 - sjf.estimationAlfa)) + (lastExecution * sjf.estimationAlfa)
	pcb.LastExecutionDetails.LastEstDuration = actualEstimation

	return actualEstimation
}

func (sjf *SjfWithoutRemovalShortTermStrategy) sortReadyQueue() {
	n := sjf.readyProcessQueue.Len()
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			est1 := sjf.buildPcbEstimation(sjf.readyProcessQueue.RetrieveByIndex(j))
			est2 := sjf.buildPcbEstimation(sjf.readyProcessQueue.RetrieveByIndex(j + 1))
			if est1 > est2 {
				majorPcb := sjf.readyProcessQueue.RetrieveByIndex(j)
				minorPcb := sjf.readyProcessQueue.RetrieveByIndex(j + 1)

				sjf.readyProcessQueue.Dequeue(majorPcb)
				sjf.readyProcessQueue.Dequeue(minorPcb)

				sjf.readyProcessQueue.InsertByIndex(minorPcb, j)
				sjf.readyProcessQueue.InsertByIndex(majorPcb, j+1)
			}
		}
	}
}

func (sjf *SjfWithoutRemovalShortTermStrategy) PerformExecProcessOperation() {
	sjf.readyProcessQueue.WaitForItems()
	sjf.sortReadyQueue()

	nextProcess := sjf.readyProcessQueue.Peek()
	if nextProcess == nil {
		sjf.readyProcessQueue.Mu.Unlock()
		return
	}

	serviceLocator := servicelocator.GetServiceLocator()
	cpuRepository := serviceLocator.RetrieveCpuInstance(nextProcess.PID)
	if cpuRepository == nil {
		slog.Info("There are not cpus available to execute PID: " + strconv.Itoa(nextProcess.PID))
		sjf.newsChannel <- dto.SchedulerNew{
			PID:          nextProcess.PID,
			ActualStatus: nextProcess.Status,
			NewStatus:    enum.ProcessStatusExec,
			Receiver:     enum.SubModuleShortTermScheduler,
		}
		sjf.readyProcessQueue.Mu.Unlock()
		return
	}

	dispatchProcessRequest := &dto.DispatchProcessRequest{
		PID:                  nextProcess.PID,
		PC:                   nextProcess.PC,
		InstructionsFileName: nextProcess.InstructionsFileName,
	}
	if err := cpuRepository.DispatchProcess(dispatchProcessRequest); err != nil {
		slog.Error("Error dispatching PID: "+strconv.Itoa(nextProcess.PID)+" to cpu: "+cpuRepository.GetID(), "error: "+err.Error())
		sjf.readyProcessQueue.Mu.Unlock()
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
