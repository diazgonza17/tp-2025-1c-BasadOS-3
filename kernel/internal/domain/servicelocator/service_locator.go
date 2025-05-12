package servicelocator

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository"
)

type cpuRepositoryControlDTO struct {
	isAvailable   bool
	cpuRepository repository.BaseCpuRepository
}

func ServiceLocatorFactory() *ServiceLocator {
	cpuRepositoriesControlList := make([]*cpuRepositoryControlDTO, 0)
	ioRepositoryByName := make(map[string]repository.BaseIoRepository)

	return newServiceLocator(
		cpuRepositoriesControlList,
		ioRepositoryByName,
	)
}

func newServiceLocator(cpuRepositoriesControl []*cpuRepositoryControlDTO, ioRepositoriesByName map[string]repository.BaseIoRepository) *ServiceLocator {
	return &ServiceLocator{
		cpuRepositoriesControlDTO: cpuRepositoriesControl,
		ioRepositoriesByName:      ioRepositoriesByName,
	}
}

type ServiceLocator struct {
	cpuRepositoriesControlDTO []*cpuRepositoryControlDTO
	ioRepositoriesByName      map[string]repository.BaseIoRepository
}

// ReturnCpuInstance it returns a instance of cpuRepository
// which is not being used. If there are not
// one available, it returns the first one in the slice
func (sl *ServiceLocator) ReturnCpuInstance() repository.BaseCpuRepository {
	if len(sl.cpuRepositoriesControlDTO) == 0 {
		return nil
	}

	for i := range sl.cpuRepositoriesControlDTO {
		if sl.cpuRepositoriesControlDTO[i].isAvailable {
			return sl.cpuRepositoriesControlDTO[i].cpuRepository
		}
	}

	return nil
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
	cpuRepositoryControlDTO := &cpuRepositoryControlDTO{
		isAvailable:   true,
		cpuRepository: cpuRepository,
	}
	sl.cpuRepositoriesControlDTO = append(sl.cpuRepositoriesControlDTO, cpuRepositoryControlDTO)
}

func (sl *ServiceLocator) AddIoInstance(ioName string, ioRepository repository.BaseIoRepository) {
	sl.ioRepositoriesByName[ioName] = ioRepository
}
