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

	shared.Logger().Info(
		fmt.Sprintf("## PID: %d - Inicio de IO - Tiempo: %d", operation.PID, operation.Time),
	)

	time.Sleep(time.Duration(operation.Time) * time.Millisecond)

	shared.Logger().Info(
		fmt.Sprintf("## PID: %d - Fin de IO", operation.PID),
	)

	err := service.kernelRepository.InformIoFinish(ctx, operation.PID)
	if err != nil {
		shared.Logger().Error(
			fmt.Sprintf("## PID: %d - Error al informar el fin de IO", operation.PID),
			err,
		)
	}
}
