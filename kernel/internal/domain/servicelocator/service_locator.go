package servicelocator

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository"
	"sync"
)

var (
	instance BaseServiceLocator
	once     sync.Once
)

func GetServiceLocator() BaseServiceLocator {
	once.Do(func() {
		instance = &ServiceLocator{}
	})
	return instance
}

// ServiceLocator singleton service locator service
type ServiceLocator struct {
	cpuRepositories []repository.BaseCpuRepository
	ioRepositories  []repository.BaseIoRepository
}

func (sl *ServiceLocator) ReturnCpuInstance() repository.BaseCpuRepository {
	if len(sl.cpuRepositories) == 0 {
		return nil
	}
	return nil // TODO: Implementar...
}

func (sl *ServiceLocator) ReturnIoInstance() repository.BaseIoRepository {
	if len(sl.ioRepositories) == 0 {
		return nil
	}
	return nil // TODO: Implementar...
}

func (sl *ServiceLocator) AddCpuInstance(cpuRepository repository.BaseCpuRepository) {
	sl.cpuRepositories = append(sl.cpuRepositories, cpuRepository)
}

func (sl *ServiceLocator) AddIoInstance(ioRepository repository.BaseIoRepository) {
	sl.ioRepositories = append(sl.ioRepositories, ioRepository)
}
