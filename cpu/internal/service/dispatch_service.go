package service

import (
	"context"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/executor"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/fetcher"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/repository"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"log/slog"
)

func DispatchServiceFactory() *DispatchService {
	memoryRepo := repository.MemoryRepositoryFactory()
	kernelRepo := repository.KernelRepositoryFactory()
	fetcherInstruction := fetcher.NewInstructionFetcher(memoryRepo)
	executorInstruction := executor.NewInstructionExecutor(memoryRepo, kernelRepo)
	return newDispatchService(fetcherInstruction, executorInstruction)
}

func newDispatchService(fetcher *fetcher.InstructionFetcher, executor *executor.InstructionExecutor) *DispatchService {
	return &DispatchService{
		fetcher:  fetcher,
		executor: executor,
	}
}

type DispatchService struct {
	fetcher  *fetcher.InstructionFetcher
	executor *executor.InstructionExecutor
}

func (service *DispatchService) Execute(dispatchRequest *contracts.DispatchRequest) {
	ctx := context.Background()

	pid := dispatchRequest.PID
	firstInstruction := dispatchRequest.PC
	instructionFileName := dispatchRequest.InstructionFileName

	instructions, err := service.fetcher.FetchAllInstructions(ctx, pid, firstInstruction, instructionFileName)
	if err != nil {
		slog.Error("Error fetching instructions", slog.Any("error", err))
		return
	}

	for _, instruction := range instructions {
		err = service.executor.ExecuteInstruction(ctx, pid, instruction)
		if err != nil {
			shared.Logger().Error("Error executing instruction",
				slog.String("operation", instruction.Operation),
				slog.Any("error", err))
			return
		}
	}

}
