package service

import (
	"context"
	"github.com/sisoputnfrba/tp-golang/memory/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/memory/internal/controller/contracts"
	"math"
)

func ReserveMemorySpaceServiceFactory() *ReserveMemorySpaceService {
	return newReserveMemoryServiceFactory()
}

func newReserveMemoryServiceFactory() *ReserveMemorySpaceService {
	return &ReserveMemorySpaceService{}
}

type ReserveMemorySpaceService struct {
}

func (service *ReserveMemorySpaceService) Execute(
	_ context.Context,
	request *contracts.MemorySpaceAvailabilityRequest,
) (*contracts.MemorySpaceAvailabilityResponse, error) {
	responseEntity := &contracts.MemorySpaceAvailabilityResponse{}

	necessarySpace := service.calculateNecessarySpace(request.PcbSize)
	freeMemorySpace := shared.GetRealMemory().GetAvailableSpace()

	if necessarySpace > freeMemorySpace {
		shared.Logger().Error("not available space to allocate new process with PID: %d", request.PID)
		return responseEntity, nil
	}
	responseEntity.IsAvailable = true

	// TODO: Crear tablas y reservar espacio
	return responseEntity, nil
}

func (service *ReserveMemorySpaceService) calculateNecessarySpace(pcbSize int) int {
	pageSize := shared.GetMemoryConfig().PageSize
	return int(math.Ceil(float64(pcbSize) / float64(pageSize)))
}

func (service *ReserveMemorySpaceService) reserveMemory(_ *contracts.MemorySpaceAvailabilityRequest, _ int) {

}
