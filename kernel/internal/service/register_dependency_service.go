package service

import (
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/servicelocator"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository/cpu"
)

func RegisterDependencyServiceFactory() *RegisterDependencyService {
	return newRegisterDependencyService(
		shared.GetServiceLocator(),
	)
}

func newRegisterDependencyService(serviceLocator servicelocator.BaseServiceLocator) *RegisterDependencyService {
	return &RegisterDependencyService{
		serviceLocator: serviceLocator,
	}
}

type RegisterDependencyService struct {
	serviceLocator servicelocator.BaseServiceLocator
}

func (service *RegisterDependencyService) RegisterIo(name, ioIp string, ioPort int) {
	// TODO: implement me
}

func (service *RegisterDependencyService) RegisterCpu(cpuIp string, cpuPort int) {
	cpuRepository := repository.CpuRepositoryFactory(cpuIp, cpuPort)
	service.serviceLocator.AddCpuInstance(cpuRepository)
}
