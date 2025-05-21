package service

import (
	"github.com/sisoputnfrba/tp-golang/cpu/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/fetcher"
)

func DispatchServiceFactory() *DispatchService {
	return newDispatchService(nil)
}

func newDispatchService(fetcher *fetcher.InstructionFetcher) *DispatchService {
	return &DispatchService{
		fetcher: fetcher,
	}
}

type DispatchService struct {
	fetcher *fetcher.InstructionFetcher
}

func (service *DispatchService) Execute(dispatchRequest *contracts.DispatchRequest) {
	pid := dispatchRequest.PID
	firstInstruction := dispatchRequest.PC

	// TODO: Iterar
	_, err := service.fetcher.FetchInstruction(nil, pid, firstInstruction)
	if err != nil {
		// TODO: Logear error
		return
	}

}
