package service

import (
	"context"
	"fmt"
	"math"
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
) (*contracts.MemorySpaceAvailabilityResponse, error) {
	responseEntity := &contracts.MemorySpaceAvailabilityResponse{}

	// Calcular frames necesarios
	frameSize := shared.GetMemoryConfig().PageSize
	framesNeeded := service.calculateFramesNeeded(request.PcbSize)
	freeMemorySpace := shared.GetRealMemory().GetAvailableSpace()

	shared.Logger().Info("Reserve memory request for PID %d: size %d bytes, frames needed: %d",
		request.PID, request.PcbSize, framesNeeded)

	// Verificar si hay espacio suficiente
	if (framesNeeded * frameSize) > freeMemorySpace {
		shared.Logger().Error(
			fmt.Sprintf("Not enough space for PID %d: need %d bytes, available %d bytes",
				request.PID,
				framesNeeded*shared.GetMemoryConfig().PageSize,
				freeMemorySpace,
			),
		)
		responseEntity.IsAvailable = false
		return responseEntity, nil
	}

	// Simular delay de acceso a memoria
	service.applyMemoryDelay()

	// Reserva el espacio en la memoria
	if err := service.reserveMemory(request, framesNeeded); err != nil {
		shared.Logger().Error("Error reserving memory for PID %d: %v", request.PID, err)
		responseEntity.IsAvailable = false
		return responseEntity, err
	}

	responseEntity.IsAvailable = true
	shared.Logger().Info(fmt.Sprintf("Memory successfully reserved for PID %d", request.PID))

	return responseEntity, nil
}

// calculateFramesNeeded calcula cuántos frames necesita un proceso
func (service *ReserveMemorySpaceService) calculateFramesNeeded(pcbSize int) int {
	pageSize := shared.GetMemoryConfig().PageSize
	return int(math.Ceil(float64(pcbSize) / float64(pageSize)))
}

// reserveMemory realiza la reserva efectiva de memoria
func (service *ReserveMemorySpaceService) reserveMemory(
	request *contracts.MemorySpaceAvailabilityRequest,
	framesNeeded int,
) error {
	realMemory := shared.GetRealMemory()
	config := shared.GetMemoryConfig()

	// 1. Verificar si el proceso ya existe en memoria
	if _, exists := realMemory.GetPCB(request.PID); exists {
		return fmt.Errorf("process with PID %d already exists in memory", request.PID)
	}

	// 2. Reservar frames en memoria física
	allocatedFrames, err := realMemory.ReserveFrames(request.PID, framesNeeded)
	if err != nil {
		return fmt.Errorf("failed to reserve frames: %w", err)
	}

	shared.Logger().Debug("Allocated frames %v for PID %d", allocatedFrames, request.PID)

	// 3. Crear la entidad PCB en memoria
	pcb := entity.NewPcbInMemory(request.PID, request.PcbSize, config.NumberOfLevels, config.EntriesPerPage)

	// 4. Asignar frames al PCB
	pcb.SetAllocatedFrames(allocatedFrames)

	// 5. Crear mapeo inicial de la tabla de páginas
	pcb.PageTable.CreateInitialMapping(request.PcbSize, allocatedFrames, config.PageSize)

	// 6. Cargar instrucciones si están disponibles
	if request.InstructionsFileName != "" {
		err = service.loadProcessInstructions(pcb, request.InstructionsFileName)
		if err != nil {
			// Si no se pueden cargar las instrucciones, liberar memoria reservada
			realMemory.FreeFrames(request.PID)
			return fmt.Errorf("failed to load instructions for PID %d: %w", request.PID, err)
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
