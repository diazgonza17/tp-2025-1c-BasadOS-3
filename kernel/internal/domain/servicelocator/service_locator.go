package servicelocator

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/queue"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository"
	"sync"
)

var serviceLocator *ServiceLocator

func InitServiceLocator() {
	serviceLocator = ServiceLocatorFactory()
}

func GetServiceLocator() *ServiceLocator {
	return serviceLocator
}

func ServiceLocatorFactory() *ServiceLocator {
	cpuRepositories := make([]repository.BaseCpuRepository, 0)
	ioRepositoryByName := make(map[string][]repository.BaseIoRepository)

	queuesByIo := make(map[string]*queue.IoRequestQueue)
	pidByCpuInExecution := make(map[string]int)
	mu := &sync.Mutex{}

	return newServiceLocator(
		cpuRepositories,
		ioRepositoryByName,
		queuesByIo,
		pidByCpuInExecution,
		mu,
	)
}

func newServiceLocator(
	cpuRepositories []repository.BaseCpuRepository,
	ioRepositoriesByName map[string][]repository.BaseIoRepository,
	queuesByIo map[string]*queue.IoRequestQueue,
	pidByCpuInExecution map[string]int,
	mu *sync.Mutex,
) *ServiceLocator {
	return &ServiceLocator{
		cpuRepositories:      cpuRepositories,
		ioRepositoriesByName: ioRepositoriesByName,
		queuesByIo:           queuesByIo,
		pidByCpuInExecution:  pidByCpuInExecution,
		mu:                   mu,
	}
}

type ServiceLocator struct {
	cpuRepositories      []repository.BaseCpuRepository
	pidByCpuInExecution  map[string]int
	ioRepositoriesByName map[string][]repository.BaseIoRepository
	queuesByIo           map[string]*queue.IoRequestQueue
	mu                   *sync.Mutex
}

// RetrieveCpuInstance it returns a instance of cpuRepository
// which is not executing any pid.
// If there are not one available, it returns null.
func (sl *ServiceLocator) RetrieveCpuInstance(pid int) repository.BaseCpuRepository {
	sl.mu.Lock()
	defer sl.mu.Unlock()

	if len(sl.cpuRepositories) == 0 {
		return nil
	}

	indexToReturn := -1
	for i, cpuRepository := range sl.cpuRepositories {
		if _, ok := sl.pidByCpuInExecution[cpuRepository.GetID()]; !ok {
			indexToReturn = i
			break
		}
	}

	if indexToReturn < 0 {
		return nil
	}

	sl.pidByCpuInExecution[sl.cpuRepositories[indexToReturn].GetID()] = pid
	return sl.cpuRepositories[indexToReturn]
}

func (sl *ServiceLocator) RetrieveUsedCpuByPid(pid int) repository.BaseCpuRepository {
	sl.mu.Lock()
	defer sl.mu.Unlock()

	var indexToReturn int
	for i, cpuRepository := range sl.cpuRepositories {
		pidInExecution, ok := sl.pidByCpuInExecution[cpuRepository.GetID()]
		if ok && pidInExecution == pid {
			indexToReturn = i
			break
		}
	}

	return sl.cpuRepositories[indexToReturn]
}

func (sl *ServiceLocator) ReplaceCpuInstance(interruptedPid, newPid int) {
	sl.mu.Lock()
	defer sl.mu.Unlock()

	for _, cpuRepository := range sl.cpuRepositories {
		pidInExecution, ok := sl.pidByCpuInExecution[cpuRepository.GetID()]
		if ok && pidInExecution == interruptedPid {
			sl.pidByCpuInExecution[cpuRepository.GetID()] = newPid
			break
		}
	}
}

// ReturnIoInstance it returns a instance of ioRepository
// which is not being used. If there are not
// one available, it returns the first one in the slice
func (sl *ServiceLocator) ReturnIoInstance(ioName string) repository.BaseIoRepository {
	sl.mu.Lock()
	defer sl.mu.Unlock()

	if len(sl.ioRepositoriesByName) == 0 {
		return nil
	}

	if repositories, exists := sl.ioRepositoriesByName[ioName]; exists {
		for i := range repositories {
			if repositories[i].IsAvailable() {
				repositories[i].Use()
				return repositories[i]
			}
		}
		return repositories[0]
	} else {
		shared.Logger().ScreenLogger().Error("service locator: There is no io device registered with name: " + ioName)
	}
	return nil
}

func (sl *ServiceLocator) EnableIoInstance(ioName string) {
	sl.mu.Lock()
	defer sl.mu.Unlock()

	if repositories, ok := sl.ioRepositoriesByName[ioName]; ok {
		for i := range repositories {
			if !repositories[i].IsAvailable() {
				repositories[i].Release()
				return
			}
		}
	}
}

func (sl *ServiceLocator) AddCpuInstance(cpuRepository repository.BaseCpuRepository) {
	sl.mu.Lock()
	defer sl.mu.Unlock()
	sl.cpuRepositories = append(sl.cpuRepositories, cpuRepository)
}

func (sl *ServiceLocator) AddIoInstance(ioName string, ioRepository repository.BaseIoRepository) {
	sl.mu.Lock()
	defer sl.mu.Unlock()
	ioRepository.Release()
	sl.ioRepositoriesByName[ioName] = append(sl.ioRepositoriesByName[ioName], ioRepository)

	if _, ok := sl.queuesByIo[ioName]; !ok {
		sl.queuesByIo[ioName] = queue.NewIoRequestQueue()
	}
}

func (sl *ServiceLocator) EnqueueIoRequest(ioReq *dto.IoRequest) {
	sl.mu.Lock()
	defer sl.mu.Unlock()
	sl.queuesByIo[ioReq.DeviceName].Enqueue(ioReq)
}

func (sl *ServiceLocator) EnableCpuInstance(releasingPID int) {
	sl.mu.Lock()
	defer sl.mu.Unlock()
	for cpuID, pid := range sl.pidByCpuInExecution {
		if pid == releasingPID {
			delete(sl.pidByCpuInExecution, cpuID)
			return
		}
	}
}

func (sl *ServiceLocator) HasAvailableCpus() bool {
	defer func() {
		sl.EnableCpuInstance(-1)
	}()

	cpu := sl.RetrieveCpuInstance(-1)
	return cpu != nil
}

func (sl *ServiceLocator) RetrieveAllCpuInstances() []repository.BaseCpuRepository {
	sl.mu.Lock()
	defer sl.mu.Unlock()

	return sl.cpuRepositories
}

func (sl *ServiceLocator) RetrieveAllServices() []string {
	result := make([]string, len(sl.cpuRepositories))

	for i := range sl.cpuRepositories {
		result[i] = fmt.Sprintf("CPU: %s", sl.cpuRepositories[i].GetID())
	}

	for name, list := range sl.ioRepositoriesByName {
		result = append(result, fmt.Sprintf("IO: %s - Quantity: %d", name, len(list)))
	}
	return result
}

func (sl *ServiceLocator) RetrieveUsedCpus() map[string]int {
	return sl.pidByCpuInExecution
}
