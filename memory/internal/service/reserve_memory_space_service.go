package service

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"time"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/allocators"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/builders"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"

	"github.com/sisoputnfrba/tp-golang/memory/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/entity"
)

func ReserveMemorySpaceServiceFactory() *ReserveMemorySpaceService {
	memoryConfig := shared.GetMemoryConfig()

	framesAllocator := allocators.NewFramesAllocator(memoryConfig.NumberOfLevels)
	pagesBuilder := builders.NewPageTableBuilder(memoryConfig.NumberOfLevels, memoryConfig.EntriesPerPage)

	return newReserveMemoryServiceFactory(pagesBuilder, framesAllocator)
}

func newReserveMemoryServiceFactory(pagesBuilder *builders.PageTableBuilder, framesAllocator *allocators.FramesAllocator) *ReserveMemorySpaceService {
	return &ReserveMemorySpaceService{
		pagesBuilder:    pagesBuilder,
		framesAllocator: framesAllocator,
	}
}

type ReserveMemorySpaceService struct {
	pagesBuilder    *builders.PageTableBuilder
	framesAllocator *allocators.FramesAllocator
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
		shared.Logger().Error(fmt.Sprintf("Error reserving memory for PID %d: %v", request.PID, err))
		return err
	}

	// Genera la entidad PCB en memoria
	pcbInMemory := service.generatePcbAdminStructures(request, allocatedFrames)
	// Registrar el PCB creado en memoria
	realMemory.RegisterPCB(pcbInMemory)

	shared.Logger().Info(fmt.Sprintf("## PID: %d - Proceso Creado - Tamaño: %d", request.PID, request.PcbSize))

	shared.Logger().Info(fmt.Sprintf("PCB for PID %d successfully created and registered", request.PID))

	return nil
}

func (service *ReserveMemorySpaceService) calculateFramesNeeded(pcbSize int) int {
	pageSize := shared.GetMemoryConfig().PageSize
	return int(math.Ceil(float64(pcbSize) / float64(pageSize)))
}

func (service *ReserveMemorySpaceService) applyMemoryDelay() {
	delayMs := shared.GetMemoryConfig().MemoryDelay
	if delayMs > 0 {
		shared.Logger().Debug(fmt.Sprintf("Applying memory delay: %d ms", delayMs))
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
	// Crear la entidad representante del PCB en la memoria
	pcb := entity.NewPcbInMemory(request.PID, request.PcbSize)
	// Construye las tablas de paginas vacias
	service.pagesBuilder.BuildMultiLevelTable(pcb)

	// Aloca los frames en las paginas
	service.framesAllocator.Allocate(pcb, allocatedFrames)

	return pcb
}
