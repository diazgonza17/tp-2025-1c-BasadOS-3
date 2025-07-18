package service

import (
	"context"
	"fmt"
	"time"

	"github.com/sisoputnfrba/tp-golang/io/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/io/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/io/internal/repository"
)

func IoServiceFactory() *IoService {
	return newIoService(repository.KernelRepositoryFactory())
}

func newIoService(kernelRepository *repository.KernelRepository) *IoService {
	return &IoService{
		kernelRepository: kernelRepository,
	}
}

type IoService struct {
	kernelRepository *repository.KernelRepository
}

func (service *IoService) Execute(operation *dto.IoOperation) {
	ctx := context.Background()
	pid := operation.PID
	dur := operation.TimeInMiliseconds

	shared.Logger().ScreenLogger().Debug(fmt.Sprintf("## PID: %d - Inicio de IO - Tiempo: %d", pid, dur))
	shared.Logger().Info(
		fmt.Sprintf("## PID: %d - Inicio de IO - Tiempo: %d", pid, dur),
	)

	time.Sleep(time.Duration(dur) * time.Millisecond)

	shared.Logger().ScreenLogger().Debug(fmt.Sprintf("## PID: %d - Fin de IO", pid))
	shared.Logger().Info(
		fmt.Sprintf("## PID: %d - Fin de IO", pid),
	)

	err := service.kernelRepository.InformIoFinish(ctx, pid)
	if err != nil {
		shared.Logger().Error(
			fmt.Sprintf("## PID: %d - Error al informar el fin de IO", pid),
			err,
		)

		shared.Logger().ScreenLogger().Error(
			fmt.Sprintf("## PID: %d - Error al informar el fin de IO", pid),
			err,
		)
	}
}
