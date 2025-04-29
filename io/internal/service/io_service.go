package service

import (
	"github.com/sisoputnfrba/tp-golang/io/internal/repository"
)

func IOServiceFactory() *IOService {
	return newIOService(repository.KernelRepositoryFactory())
}

func newIOService(kernelRepository *repository.KernelRepository) *IOService {
	return &IOService{
		kernelRepository: kernelRepository,
	}
}

type IOService struct {
	kernelRepository *repository.KernelRepository
}

func (service *IOService) Execute() {

}
