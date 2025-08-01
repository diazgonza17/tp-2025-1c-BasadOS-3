package orchestrator

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/executor"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/fetcher"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/mmu"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/repository"
)

func FactoryOrchestrator(interruptQueue *queue.InterruptQueue) *Orchestrator {
	memoryRepo := repository.MemoryRepositoryFactory()
	kernelRepo := repository.KernelRepositoryFactory()
	memoryManageUnit := mmu.RetrieveMMU()
	fetcherInstruction := fetcher.NewInstructionFetcher(memoryRepo)
	executorInstruction := executor.NewInstructionExecutor(memoryRepo, kernelRepo, memoryManageUnit)
	return newOrchestrator(fetcherInstruction, executorInstruction, interruptQueue)
}

func newOrchestrator(fetcher *fetcher.InstructionFetcher, executor *executor.InstructionExecutor, interruptQueue *queue.InterruptQueue) *Orchestrator {
	return &Orchestrator{
		fetcher:             fetcher,
		instructionExecutor: executor,
		interruptQueue:      interruptQueue,
	}
}

type Orchestrator struct {
	fetcher             *fetcher.InstructionFetcher
	instructionExecutor *executor.InstructionExecutor
	interruptQueue      *queue.InterruptQueue
}

func (orchestrator *Orchestrator) Execute(dispatchRequest *contracts.DispatchRequest) {
	ctx := context.Background()

	basicExecData := &dto.ExecutionBasicData{
		PC: dispatchRequest.PC,
	}
	basicExecData.PidDto = &dto.PidDto{PID: dispatchRequest.PID}
	instructionFileName := dispatchRequest.InstructionFileName

	for {
		instruction, err := orchestrator.fetcher.FetchNextInstruction(ctx, basicExecData, instructionFileName)
		if err != nil {
			shared.Logger().ScreenLogger().Error(fmt.Sprintf("Error fetching instruction PID: %d, PC: %d, error: %s", dispatchRequest.PID, dispatchRequest.PC, err.Error()))
			return
		}

		if instruction.IsEmpty() {
			shared.Logger().ScreenLogger().Error("Instruction is empty, forcing to exit")
			instruction.Operation = "EXIT"
		}

		err = orchestrator.instructionExecutor.ExecuteInstruction(ctx, basicExecData, instruction)
		if err != nil {
			shared.Logger().ScreenLogger().Error(fmt.Sprintf("Error executing instruction operation: %s, error: %s", instruction.Operation, err.Error()))
			return
		}

		if basicExecData.PC == -1 {
			break
		}

		if interrupt := orchestrator.interruptQueue.Peek(); interrupt != nil {
			orchestrator.interruptQueue.DequeueFirst()
			shared.Logger().ScreenLogger().Debug("Interrupt received...")

			shared.Logger().Info(fmt.Sprintf("## Llega interrupción al puerto Interrupt razon: %s", interrupt.Reason))

			if err = orchestrator.instructionExecutor.ConfirmInterrupt(ctx, basicExecData, interrupt.Reason); err != nil {
				shared.Logger().ScreenLogger().Error(fmt.Sprintf("error confirming interrupt, error detail: %s", err.Error()))
			}

			shared.Logger().ScreenLogger().Debug(fmt.Sprintf("Interruption confirmation sended to kernel (PID: %d)", basicExecData.PID))

			break
		}
	}
	shared.Logger().ScreenLogger().Debug("CPU available....")
}
