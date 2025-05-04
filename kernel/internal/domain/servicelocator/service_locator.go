package servicelocator

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository"
)

func ServiceLocatorFactory() *ServiceLocator {
	cpuRepositoryList := make([]repository.BaseCpuRepository, 0)
	ioRepositoryByName := make(map[string]repository.BaseIoRepository)

	return newServiceLocator(
		cpuRepositoryList,
		ioRepositoryByName,
	)
}

func newServiceLocator(cpuRepositories []repository.BaseCpuRepository, ioRepositoriesByName map[string]repository.BaseIoRepository) *ServiceLocator {
	return &ServiceLocator{
		cpuRepositories:      cpuRepositories,
		ioRepositoriesByName: ioRepositoriesByName,
	}
}

// ServiceLocator singleton service locator service
type ServiceLocator struct {
	cpuRepositories      []repository.BaseCpuRepository
	ioRepositoriesByName map[string]repository.BaseIoRepository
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
	if len(sl.ioRepositoriesByName) == 0 {
		return nil
	}

	if repo, ok := sl.ioRepositoriesByName[ioName]; ok {
		return repo
	}

	return nil
}

func (sl *ServiceLocator) AddCpuInstance(cpuRepository repository.BaseCpuRepository) {
	sl.cpuRepositories = append(sl.cpuRepositories, cpuRepository)
}

func (sl *ServiceLocator) AddIoInstance(ioName string, ioRepository repository.BaseIoRepository) {
	sl.ioRepositoriesByName[ioName] = ioRepository
}
