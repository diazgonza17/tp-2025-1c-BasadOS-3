package service

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/allocators"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/builders"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"
	"math"
	"net/http"
	"time"

	"github.com/sisoputnfrba/tp-golang/memory/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/entity"
)

func ReserveMemorySpaceServiceFactory() *ReserveMemorySpaceService {
	return newReserveMemoryServiceFactory()
}

func newReserveMemoryServiceFactory() *ReserveMemorySpaceService {
	return &ReserveMemorySpaceService{}
}

type ReserveMemorySpaceService struct {
}

func (service *ReserveMemorySpaceService) Execute(ctx context.Context, request *dto.ReserveMemorySpaceRequest) errorhandler.ApiError {
	// Calcular frames necesarios
	frameSize := shared.GetMemoryConfig().PageSize
	framesNeeded := service.calculateFramesNeeded(request.PcbSize)

	// Obtencion del espacio disponible
	realMemory := shared.GetRealMemory()
	freeMemorySpace := realMemory.GetAvailableSpace()

	// Verificar si hay espacio suficiente
	if (framesNeeded * frameSize) > freeMemorySpace {
		err := fmt.Errorf("not enough space for PID %d: need %d bytes, available %d bytes",
			request.PID,
			framesNeeded*shared.GetMemoryConfig().PageSize,
			freeMemorySpace,
		)
		shared.Logger().Error(err.Error())
		return errorhandler.NewApiError(ctx, "reserve memory", "not enough space", "reserveMemorySpaceService", http.StatusInsufficientStorage, err)
	}

	// Delay de acceso a memoria
	service.applyMemoryDelay()

	// Reserva el espacio en la memoria real
	allocatedFrames, err := service.reserveRealMemory(ctx, request, framesNeeded)
	if err != nil {
		shared.Logger().Error("Error reserving memory for PID %d: %v", request.PID, err)
		return err
	}

	// Genera la entidad PCB en memoria
	pcbInMemory := service.generatePcbAdminStructures(request, allocatedFrames)

	// Registrar PCB creado en memoria
	realMemory.RegisterPCB(pcbInMemory)

	// Construye las tablas del proceso

	shared.Logger().Info("PCB for PID %d successfully created and registered", request.PID)

	return nil
}

func (service *ReserveMemorySpaceService) calculateFramesNeeded(pcbSize int) int {
	pageSize := shared.GetMemoryConfig().PageSize
	return int(math.Ceil(float64(pcbSize) / float64(pageSize)))
}

func (service *ReserveMemorySpaceService) applyMemoryDelay() {
	delayMs := shared.GetMemoryConfig().MemoryDelay
	if delayMs > 0 {
		shared.Logger().Debug("Applying memory delay: %d ms", delayMs)
		time.Sleep(time.Duration(delayMs) * time.Millisecond)
	}
}

func (service *ReserveMemorySpaceService) reserveRealMemory(ctx context.Context, request *dto.ReserveMemorySpaceRequest, framesNeeded int) ([]int, errorhandler.ApiError) {
	var reserveError error
	realMemory := shared.GetRealMemory()

	// 1. Verificar si el proceso ya existe en memoria
	if _, exists := realMemory.GetPCB(request.PID); exists {
		conflictErr := fmt.Errorf("process with PID %d already exists in memory", request.PID)
		return nil, errorhandler.NewApiError(ctx, "reserve memory", "memory conflict", "reserveMemorySpaceService", http.StatusConflict, conflictErr)
	}

	// 2. Reservar frames en memoria física
	allocatedFrames, err := realMemory.ReserveFrames(request.PID, framesNeeded)
	if err != nil {
		reserveError = fmt.Errorf("failed to reserve frames: %w", err)
		return nil, errorhandler.NewInternalServerApiError(ctx, "reserve memory", "reserve frames", "reserveMemorySpaceService", reserveError)
	}

	return allocatedFrames, nil
}

func (service *ReserveMemorySpaceService) generatePcbAdminStructures(request *dto.ReserveMemorySpaceRequest, allocatedFrames []int) *entity.PcbInMemory {
	tableLevels := shared.GetMemoryConfig().NumberOfLevels
	entriesPerLevel := shared.GetMemoryConfig().EntriesPerPage

	// Crear la entidad representante del PCB en la memoria
	pcb := entity.NewPcbInMemory(request.PID, request.PcbSize)

	// Buildea las tablas de paginas vacias
	pageTableBuilder := builders.NewPageTableBuilder(tableLevels, entriesPerLevel)
	pageTableBuilder.BuildMultiLevelTable(pcb)

	// Alloca los frames en las paginas
	framesAllocator := allocators.NewFramesAllocator(tableLevels)
	framesAllocator.Allocate(pcb, allocatedFrames)

	return pcb
}
