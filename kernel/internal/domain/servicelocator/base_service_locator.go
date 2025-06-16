package servicelocator

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository"
)

type BaseServiceLocator interface {
	AddIoInstance(ioName string, ioRepository repository.BaseIoRepository)
	AddCpuInstance(ioRepository repository.BaseCpuRepository)
	RetrieveCpuInstance(pid int, flag string) repository.BaseCpuRepository
	EnableCpuInstance(releasingPID int)
	ReturnIoInstance(ioName string) repository.BaseIoRepository
}
