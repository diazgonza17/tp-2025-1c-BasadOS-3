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
	ioRepositories  map[string]repository.BaseIoRepository
}

// ReturnCpuInstance it returns a instance of cpuRepository
// which is not being used. If there are not
// one available, it returns the first one in the slice
func (sl *ServiceLocator) ReturnCpuInstance() repository.BaseCpuRepository {
	if len(sl.cpuRepositories) == 0 {
		return nil
	}

	for i := range sl.cpuRepositories {
		if sl.cpuRepositories[i].IsAvailable() {
			return sl.cpuRepositories[i]
		}
	}

	return sl.cpuRepositories[0]
}

// ReturnIoInstance it returns a instance of ioRepository
// which is not being used. If there are not
// one available, it returns the first one in the slice
func (sl *ServiceLocator) ReturnIoInstance(ioName string) repository.BaseIoRepository {
	if len(sl.ioRepositories) == 0 {
		return nil
	}

	if repo, ok := sl.ioRepositories[ioName]; ok {
		return repo
	}

	return nil
}

func (sl *ServiceLocator) AddCpuInstance(cpuRepository repository.BaseCpuRepository) {
	sl.cpuRepositories = append(sl.cpuRepositories, cpuRepository)
}

func (sl *ServiceLocator) AddIoInstance(ioName string, ioRepository repository.BaseIoRepository) {
	sl.ioRepositories[ioName] = ioRepository
}
