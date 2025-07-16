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
	"log/slog"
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
			shared.Logger().Error("Error fetching instruction",
				slog.Int("PID", basicExecData.PID),
				slog.Int("PC", basicExecData.PC),
				slog.Any("error", err))
			return
		}

		err = orchestrator.instructionExecutor.ExecuteInstruction(ctx, basicExecData, instruction)
		if err != nil {
			shared.Logger().Error("Error executing instruction",
				slog.String("operation", instruction.Operation),
				slog.Any("error", err))
			return
		}

		if basicExecData.PC == -1 {
			break
		}

		if interrupt := orchestrator.interruptQueue.Peek(); interrupt != nil {
			orchestrator.interruptQueue.DequeueFirst()
			// TODO: Implementar escribir paginas de la cache modificadas en memoria

			shared.Logger().Info(
				fmt.Sprintf("## Interruption received by orchestrator. Reason: %s", interrupt.Reason),
			)

			if err = orchestrator.instructionExecutor.ConfirmInterrupt(ctx, basicExecData, interrupt.Reason); err != nil {
				shared.Logger().Error("Error confirming interrupt", slog.Any("error", err))
			}

			return
		}
	}
}
