package servicelocator

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository"
)

type BaseQueue interface {
}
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
	queuesByIo                map[string]*queue.IoRequestQueue
}

// ReturnCpuInstance it returns a instance of cpuRepository
// which is not being used and its index in the list of repositories.
// If there are not one available, it returns null and -1.
func (sl *ServiceLocator) ReturnCpuInstance() (int, repository.BaseCpuRepository) {
	if len(sl.cpuRepositoriesControlDTO) == 0 {
		return -1, nil
	}

	for index := range sl.cpuRepositoriesControlDTO {
		if sl.cpuRepositoriesControlDTO[index].isAvailable {
			sl.cpuRepositoriesControlDTO[index].isAvailable = false
			return index, sl.cpuRepositoriesControlDTO[index].cpuRepository
		}
	}

	return -1, nil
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
	cpuRepositoryDTO := &cpuRepositoryControlDTO{
		isAvailable:   true,
		cpuRepository: cpuRepository,
	}
	sl.cpuRepositoriesControlDTO = append(sl.cpuRepositoriesControlDTO, cpuRepositoryDTO)
}

func (sl *ServiceLocator) AddIoInstance(ioName string, ioRepository repository.BaseIoRepository) {
	sl.ioRepositoriesByName[ioName] = ioRepository
}

func (sl *ServiceLocator) EnableCpuInstance(index int) {
	sl.cpuRepositoriesControlDTO[index].isAvailable = true
}
