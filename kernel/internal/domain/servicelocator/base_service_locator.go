package servicelocator

import (
	"github.com/sisoputnfrba/tp-golang/kernel/internal/repository"
)

type BaseServiceLocator interface {
	AddIoInstance(ioRepository repository.BaseIoRepository)
	AddCpuInstance(ioRepository repository.BaseCpuRepository)
	ReturnCpuInstance() repository.BaseCpuRepository
	ReturnIoInstance() repository.BaseIoRepository
}
