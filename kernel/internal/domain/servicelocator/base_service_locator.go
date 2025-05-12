package servicelocator

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository"
)

type BaseServiceLocator interface {
	AddIoInstance(ioName string, ioRepository repository.BaseIoRepository)
	AddCpuInstance(ioRepository repository.BaseCpuRepository)
	ReturnCpuInstance() (int, repository.BaseCpuRepository)
	ReturnIoInstance(ioName string) repository.BaseIoRepository
}
