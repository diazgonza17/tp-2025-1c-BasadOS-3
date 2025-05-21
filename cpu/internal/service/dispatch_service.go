package service

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/executor"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/fetcher"
)

func DispatchServiceFactory() *DispatchService {
	return newDispatchService(nil, nil)
}

func newDispatchService(fetcher *fetcher.InstructionFetcher, executor *executor.InstructionExecutor) *DispatchService {
	return &DispatchService{
		fetcher:  fetcher,
		executor: executor,
	}
}

type DispatchService struct { // TODO : Inicializar atributos
	fetcher  *fetcher.InstructionFetcher
	executor *executor.InstructionExecutor
}

func (service *DispatchService) Execute(dispatchRequest *contracts.DispatchRequest) {
	pid := dispatchRequest.PID
	firstInstruction := dispatchRequest.PC

	instructions, err := service.fetcher.FetchAllInstructions(nil, pid, firstInstruction)
	if err != nil {
		// TODO: Logear error
		return
	}

	for _, instruction := range instructions {
		// TODO: Iterar instrucciones y executarlas (llamando al executor)
		fmt.Print(instruction)
	}

}
