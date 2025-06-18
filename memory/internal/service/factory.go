package service

import (
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/entity"
	"github.com/sisoputnfrba/tp-golang/memory/internal/manager"
	"github.com/sisoputnfrba/tp-golang/memory/internal/swap"
)

func UserMemoryServiceFactory(cfg dto.MemoryConfig) *UserMemoryService {
	mem := entity.NewMemory(cfg.MemorySize, cfg.PageSize)
	op := manager.NewOperationManager()

	swapMgr, err := swap.NewSwapManager(cfg.SwapfilePath, cfg.PageSize, cfg.SwapDelay)
	if err != nil {
		panic("No se pudo iniciar SwapManager")
	}

	return &UserMemoryService{
		memory:               mem,
		pageTableByPID:       make(map[int]*domain.PageTable),
		instructionsByPID:    make(map[int][]domain.Instruction),
		allocatedFramesByPID: make(map[int][]int),
		opManager:            op,
		swap:                 swapMgr,
		delayMs:              cfg.MemoryDelay,
		levels:               cfg.NumberOfLevels,
		entriesPerLevel:      cfg.EntriesPerPage,
	}
}
