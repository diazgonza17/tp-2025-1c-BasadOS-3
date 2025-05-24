package servicelocator

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository"
)

var serviceLocator *ServiceLocator

func InitServiceLocator() {
	serviceLocator = ServiceLocatorFactory()
}

func GetServiceLocator() *ServiceLocator {
	return serviceLocator
}

type cpuRepositoryControlDTO struct {
	isAvailable   bool
	cpuRepository repository.BaseCpuRepository
}

func ServiceLocatorFactory() *ServiceLocator {
	cpuRepositoriesControlList := make([]*cpuRepositoryControlDTO, 0)
	ioRepositoryByName := make(map[string]repository.BaseIoRepository)
	queuesByIo := make(map[string]*queue.IoRequestQueue)

	return newServiceLocator(
		cpuRepositoriesControlList,
		ioRepositoryByName,
		queuesByIo,
	)
}

func newServiceLocator(cpuRepositoriesControl []*cpuRepositoryControlDTO, ioRepositoriesByName map[string]repository.BaseIoRepository, queuesByIo map[string]*queue.IoRequestQueue) *ServiceLocator {
	return &ServiceLocator{
		cpuRepositoriesControlDTO: cpuRepositoriesControl,
		ioRepositoriesByName:      ioRepositoriesByName,
		queuesByIo:                queuesByIo,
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
	if _, ok := sl.queuesByIo[ioName]; !ok {
		sl.queuesByIo[ioName] = queue.NewIoRequestQueue()
	}
}

func (sl *ServiceLocator) EnqueueIoRequest(ioReq *dto.IoRequest) {
	sl.queuesByIo[ioReq.DeviceName].Enqueue(ioReq)
}

func (sl *ServiceLocator) EnableCpuInstance(index int) {
	sl.cpuRepositoriesControlDTO[index].isAvailable = true
}
