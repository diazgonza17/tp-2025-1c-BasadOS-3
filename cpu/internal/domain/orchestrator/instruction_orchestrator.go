package orchestrator

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/executor"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/fetcher"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/repository"
	"log/slog"
)

func FactoryOrchestrator(interruptQueue *queue.InterruptQueue) *Orchestrator {
	memoryRepo := repository.MemoryRepositoryFactory()
	kernelRepo := repository.KernelRepositoryFactory()
	fetcherInstruction := fetcher.NewInstructionFetcher(memoryRepo)
	executorInstruction := executor.NewInstructionExecutor(memoryRepo, kernelRepo)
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

	pid := dispatchRequest.PID
	pc := dispatchRequest.PC
	instructionFileName := dispatchRequest.InstructionFileName

	for {
		instruction, err := orchestrator.fetcher.FetchNextInstruction(ctx, pid, pc, instructionFileName)
		if err != nil {
			shared.Logger().Error("Error fetching instruction",
				slog.Int("pid", pid),
				slog.Int("pc", pc),
				slog.Any("error", err))
			return
		}

		err = orchestrator.instructionExecutor.ExecuteInstruction(ctx, pid, pc, instruction)
		if err != nil {
			shared.Logger().Error("Error executing instruction",
				slog.String("operation", instruction.Operation),
				slog.Any("error", err))
			return
		}

		if updated := orchestrator.instructionExecutor.GetUpdatedPC(); updated != nil {
			pc = *updated
		} else {
			pc++
		}

		if interrupt := orchestrator.interruptQueue.Peek(); interrupt != nil {
			shared.Logger().Info(
				fmt.Sprintf("## Llega interrupción al puerto Interrupt - Motivo: %s", interrupt.Reason),
			)

			if err := orchestrator.instructionExecutor.ConfirmInterrupt(ctx, pid, pc, interrupt.Reason); err != nil {
				shared.Logger().Error("Error confirming interrupt", slog.Any("error", err))
			}

			return
		}
	}
}
