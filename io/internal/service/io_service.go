package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/io/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/io/internal/repository"
)

func IOServiceFactory() *IOService {
	return newIOService(repository.KernelRepositoryFactory())
}

func newIOService(kernelRepository *repository.KernelRepository) *IOService {
	return &IOService{
		kernelRepository: kernelRepository,
	}
}

type IOService struct {
	kernelRepository *repository.KernelRepository
}

func (service *IOService) Execute(myDto *dto.IORequestDto, ctx context.Context) {

	slog.Info(fmt.Sprintf("hola"), myDto)
	shared.Logger().Info(
		fmt.Sprintf("## PID: %d - Inicio de IO - Tiempo: %d", myDto.PID, myDto.Time),
	)

	time.Sleep(time.Duration(myDto.Time) * time.Millisecond)

	shared.Logger().Info(
		fmt.Sprintf("## PID: %d - Fin de IO", myDto.PID),
	)

	err := service.kernelRepository.InformIOFinish(ctx, myDto.PID)
	if err != nil {
		shared.Logger().Error(
			fmt.Sprintf("## PID: %d - Error al informar el fin de IO", myDto.PID),
			err,
		)
	}
}
