package shorttermscheduler

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/helpers"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/servicelocator"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository"
	"strconv"
)

func SjfWithRemovalShortTermStrategyFactory() *SjfWithRemovalShortTermStrategy {
	alfa, err := strconv.ParseFloat(shared.GetKernelConfig().Alpha, 64)
	if err != nil {
		shared.Logger().ScreenLogger().Error("Invalid alpha value in config: " + shared.GetKernelConfig().Alpha)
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

	newsChannel                  chan dto.SchedulerNew
	interruptConfirmationChannel chan int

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
	sjf.interruptConfirmationChannel = data.InterruptConfirmationChan
}

func (sjf *SjfWithRemovalShortTermStrategy) PerformExecProcessOperation() {
	sjf.readyProcessQueue.WaitForItems()
	sjf.estimationHelper.SortQueue(sjf.readyProcessQueue)

	// 1. Tomar el primero de la cola de ready
	bestEstimationProcess := sjf.readyProcessQueue.Peek()
	sjf.readyProcessQueue.Mu.Unlock()
	if bestEstimationProcess == nil {
		sjf.readyProcessQueue.ItemReleased()
		return
	}

	// 2. Si hay cpus disponibles ejecuto nuevos procesos
	if servicelocator.GetServiceLocator().HasAvailableCpus() {
		// 2.5 Lo despacho y muevo ese proceso a ejecucion
		cpuInstance := servicelocator.GetServiceLocator().RetrieveCpuInstance(bestEstimationProcess.PID)
		if cpuInstance == nil {
			shared.Logger().ScreenLogger().Debug("there is no cpu available to dispatch process with PID: ", bestEstimationProcess.PID)
			sjf.readyProcessQueue.ItemReleased()
			return
		}

		if err := sjf.dispatchProcessToCpu(cpuInstance, bestEstimationProcess); err != nil {
			sjf.readyProcessQueue.ItemReleased()
			return
		}

		sjf.readyProcessQueue.Mu.Lock()
		sjf.readyProcessQueue.Dequeue(bestEstimationProcess)
		sjf.readyProcessQueue.Mu.Unlock()

		bestEstimationProcess.ChangeStatus(enum.ProcessStatusExec)

		sjf.execProcessQueue.Mu.Lock()
		sjf.execProcessQueue.Enqueue(bestEstimationProcess)
		sjf.execProcessQueue.Mu.Unlock()
		sjf.execProcessQueue.ItemReleased()

		return
	}

	processInExecution := sjf.execProcessQueue.Peek()
	if processInExecution == nil {
		shared.Logger().ScreenLogger().Debug("there is no process in execution queue")
		sjf.newsChannel <- dto.SchedulerNew{
			ActualStatus: enum.ProcessStatusReady,
			NewStatus:    enum.ProcessStatusExec,
		}
		return
	}

	// 3. Comparar su ultima estimacion
	bestEst := sjf.estimationHelper.BuildPcbEstimation(bestEstimationProcess)
	currentEst := sjf.estimationHelper.BuildPcbEstimation(processInExecution)
	if bestEst >= currentEst {
		sjf.readyProcessQueue.ItemReleased()
		sjf.execProcessQueue.ItemReleased()
		return
	}

	// 4. Se desaloja el proceso en ejecucion --> llamado al repo de cpu
	interruptRequest := &dto.InterruptRequest{
		PID:              processInExecution.PID,
		InterruptMessage: "best estimated process has come",
	}

	serviceLocator := servicelocator.GetServiceLocator()
	usedCpuInstance := serviceLocator.RetrieveUsedCpuByPid(processInExecution.PID)

	if err := usedCpuInstance.SendInterrupt(interruptRequest); err != nil {
		shared.Logger().ScreenLogger().Error("error interrupting cpu with pid: "+strconv.Itoa(interruptRequest.PID), err.Error())
		sjf.readyProcessQueue.Mu.Unlock()
		sjf.newsChannel <- dto.SchedulerNew{
			PID:          bestEstimationProcess.PID,
			ActualStatus: enum.ProcessStatusReady,
			NewStatus:    enum.ProcessStatusExec,
			Receiver:     enum.SubModuleShortTermScheduler,
		}
		return
	}

	// 4.1 Espera la confirmacion de cpu de que desalojo correctamente
	sjf.WaitForInterruptConfirmation()

	shared.Logger().Info(fmt.Sprintf("## (PID %d) - Desalojado por algoritmo SJF", processInExecution.PID))

	// 4.2 Remplazo el pid que usa el cpu del que fue interrumpido
	serviceLocator.ReplaceCpuInstance(processInExecution.PID, bestEstimationProcess.PID)

	// 5. El proceso viejo lo cambio a ready y lo encolo en la ready
	sjf.execProcessQueue.Mu.Lock()
	sjf.execProcessQueue.Dequeue(processInExecution)
	sjf.execProcessQueue.Mu.Unlock()

	processInExecution.ChangeStatus(enum.ProcessStatusReady)
	sjf.readyProcessQueue.Mu.Lock()
	sjf.readyProcessQueue.Enqueue(processInExecution)
	sjf.readyProcessQueue.Mu.Unlock()
	sjf.readyProcessQueue.ItemReleased()

	// 6. Cuando el cpu conteste exitosamente, despacho el proceso nuevo.
	if dispatchErr := sjf.dispatchProcessToCpu(usedCpuInstance, bestEstimationProcess); dispatchErr != nil {
		shared.Logger().ScreenLogger().Error(fmt.Sprintf("error dispatching a process with pid %s after remove another from cpu", strconv.Itoa(bestEstimationProcess.PID)))
		sjf.newsChannel <- dto.SchedulerNew{
			PID:          bestEstimationProcess.PID,
			ActualStatus: enum.ProcessStatusReady,
			NewStatus:    enum.ProcessStatusExec,
			Receiver:     enum.SubModuleShortTermScheduler,
		}
		sjf.readyProcessQueue.ItemReleased()
		return
	}

	sjf.readyProcessQueue.Mu.Lock()
	sjf.readyProcessQueue.Dequeue(bestEstimationProcess)
	sjf.readyProcessQueue.Mu.Unlock()

	bestEstimationProcess.ChangeStatus(enum.ProcessStatusExec)

	sjf.execProcessQueue.Mu.Lock()
	sjf.execProcessQueue.Enqueue(bestEstimationProcess)
	sjf.execProcessQueue.Mu.Unlock()
	sjf.execProcessQueue.ItemReleased()
}

func (sjf *SjfWithRemovalShortTermStrategy) WaitForInterruptConfirmation() {
	select {
	case pidConfirmation := <-sjf.interruptConfirmationChannel:
		shared.Logger().Info(fmt.Sprintf("Confirmacion de PID %d interruptido recibida", pidConfirmation))
		return
	}
}

func (sjf *SjfWithRemovalShortTermStrategy) dispatchProcessToCpu(cpuInstance repository.BaseCpuRepository, pcb *entity.PCB) error {
	dispatchRequest := &dto.DispatchProcessRequest{
		PID:                  pcb.PID,
		PC:                   pcb.PC,
		InstructionsFileName: pcb.InstructionsFileName,
	}

	if err := cpuInstance.DispatchProcess(dispatchRequest); err != nil {
		shared.Logger().Error("failed to dispatch process with PID: ", pcb.PID)
		return err
	}
	return nil
}

// RetrieveNextProcessToExecute It retrieves the best estimated process in ready process queue.
func (sjf *SjfWithRemovalShortTermStrategy) RetrieveNextProcessToExecute() *entity.PCB {
	sjf.readyProcessQueue.Mu.Lock()
	defer sjf.readyProcessQueue.Mu.Unlock()

	sjf.estimationHelper.SortQueue(sjf.readyProcessQueue)

	return sjf.readyProcessQueue.Peek()
}
