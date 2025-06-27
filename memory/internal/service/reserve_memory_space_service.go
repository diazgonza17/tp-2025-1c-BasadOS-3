package service

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"math"
	"net/http"
	"time"

	"github.com/sisoputnfrba/tp-golang/memory/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/memory/internal/controller/contracts"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/helpers"
)

func ReserveMemorySpaceServiceFactory() *ReserveMemorySpaceService {
	return newReserveMemoryServiceFactory()
}

func newReserveMemoryServiceFactory() *ReserveMemorySpaceService {
	return &ReserveMemorySpaceService{}
}

type ReserveMemorySpaceService struct {
}

func (service *ReserveMemorySpaceService) Execute(
	ctx context.Context,
	request *contracts.MemorySpaceAvailabilityRequest,
) errorhandler.ApiError {
	// Calcular frames necesarios
	frameSize := shared.GetMemoryConfig().PageSize
	framesNeeded := service.calculateFramesNeeded(request.PcbSize)
	freeMemorySpace := shared.GetRealMemory().GetAvailableSpace()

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

	// Simular delay de acceso a memoria
	service.applyMemoryDelay()

	// Reserva el espacio en la memoria
	if err := service.reserveMemory(ctx, request, framesNeeded); err != nil {
		shared.Logger().Error("Error reserving memory for PID %d: %v", request.PID, err)
		return err
	}

	shared.Logger().Info(fmt.Sprintf("Memory successfully reserved for PID %d", request.PID))
	return nil
}

// calculateFramesNeeded calcula cuántos frames necesita un proceso
func (service *ReserveMemorySpaceService) calculateFramesNeeded(pcbSize int) int {
	pageSize := shared.GetMemoryConfig().PageSize
	return int(math.Ceil(float64(pcbSize) / float64(pageSize)))
}

// reserveMemory realiza la reserva efectiva de memoria
func (service *ReserveMemorySpaceService) reserveMemory(ctx context.Context, request *contracts.MemorySpaceAvailabilityRequest, framesNeeded int) errorhandler.ApiError {
	var reserveError error
	realMemory := shared.GetRealMemory()
	config := shared.GetMemoryConfig()

	// 1. Verificar si el proceso ya existe en memoria
	if _, exists := realMemory.GetPCB(request.PID); exists {
		conflictErr := fmt.Errorf("process with PID %d already exists in memory", request.PID)
		return errorhandler.NewApiError(ctx, "reserve memory", "memory conflict", "reserveMemorySpaceService", http.StatusConflict, conflictErr)
	}

	// 2. Reservar frames en memoria física
	allocatedFrames, err := realMemory.ReserveFrames(request.PID, framesNeeded)
	if err != nil {
		reserveError = fmt.Errorf("failed to reserve frames: %w", err)
		return errorhandler.NewInternalServerApiError(ctx, "reserve memory", "reserve frames", "reserveMemorySpaceService", reserveError)
	}

	// 3. Crear la entidad PCB en memoria
	pcb := entity.NewPcbInMemory(request.PID, request.PcbSize, config.NumberOfLevels, config.EntriesPerPage)

	// 4. Asignar frames al PCB
	pcb.SetAllocatedFrames(allocatedFrames)

	// 5. Crear mapeo inicial de la tabla de páginas
	//pcb.PageTable.CreateInitialMapping(request.PcbSize, allocatedFrames, config.PageSize) // TODO: Por el momento no queremos que construya las tablas de paginas

	// 6. Cargar instrucciones si están disponibles
	if request.InstructionsFileName != "" {
		if err = service.loadProcessInstructions(pcb, request.InstructionsFileName); err != nil {
			// Si no se pueden cargar las instrucciones, liberar memoria reservada
			//realMemory.FreeFrames(request.PID) // TODO: Por el momento no queremos que rompa si no puede cargar las instrucciones
			shared.Logger().Info(fmt.Sprintf("failed to load instructions for PID %d: %s", request.PID, err.Error()))
		}
	}

	// 7. Registrar PCB en memoria
	realMemory.RegisterPCB(pcb)

	shared.Logger().Info("PCB for PID %d successfully created and registered", request.PID)
	return nil
}

// loadProcessInstructions carga las instrucciones del proceso
func (service *ReserveMemorySpaceService) loadProcessInstructions(
	pcb *entity.PcbInMemory,
	instructionsFileName string,
) error {
	// Usar el loader existente para cargar instrucciones desde archivo
	instructionsLoader := helpers.NewInstructionsFileLoader()
	instructions, err := instructionsLoader.Load(instructionsFileName)
	if err != nil {
		return fmt.Errorf("failed to load instructions from file %s: %w", instructionsFileName, err)
	}

	shared.Logger().Debug("Successfully loaded %d instructions from file: %s for PID %d",
		len(instructions), instructionsFileName, pcb.PID)

	pcb.SetInstructions(instructions)
	return nil
}

// applyMemoryDelay aplica el delay configurado para simular acceso a memoria
func (service *ReserveMemorySpaceService) applyMemoryDelay() {
	delayMs := shared.GetMemoryConfig().MemoryDelay
	if delayMs > 0 {
		shared.Logger().Debug("Applying memory delay: %d ms", delayMs)
		time.Sleep(time.Duration(delayMs) * time.Millisecond)
	}
}
