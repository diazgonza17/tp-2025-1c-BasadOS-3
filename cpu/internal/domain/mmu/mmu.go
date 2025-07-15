package mmu

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/cache"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/tlb"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/repository"
	"math"
	"time"
)

func MemoryManagementUnitFactory() *MemoryManagementUnit {
	return newMmu(
		repository.MemoryRepositoryFactory(),
		cache.PageCacheFactory(),
		tlb.TranslationLookAsideBufferFactory(),
	)
}

func newMmu(memoryRepo *repository.MemoryRepository, pageCache *cache.PageCache, tlb *tlb.TranslationLookAsideBuffer) *MemoryManagementUnit {
	return &MemoryManagementUnit{
		memoryRepository: memoryRepo,
		cache:            pageCache,
		tlb:              tlb,
	}
}

type MemoryManagementUnit struct {
	memoryRepository *repository.MemoryRepository
	cache            *cache.PageCache
	tlb              *tlb.TranslationLookAsideBuffer
}

func (mmu *MemoryManagementUnit) ParseLogicalDirection(pid int, logicalDirection int) (pageNum int, offset int, entries []int) {
	cpuConfig := shared.GetCpuConfig()
	numberOfLevels := cpuConfig.NumberOfLevels
	entriesPerPage := cpuConfig.EntriesPerPage
	pageSize := cpuConfig.PageSize

	entries = make([]int, numberOfLevels)
	pageNumber := int(math.Floor(float64(logicalDirection / pageSize)))
	offset = logicalDirection % pageSize

	for entryIndex := range entries {
		entries[entryIndex] = mmu.buildEntryByLevel(entriesPerPage, numberOfLevels, pageNumber, entryIndex)
	}

	return pageNumber, offset, entries
}

func (mmu *MemoryManagementUnit) ReadByteByDirection(ctx context.Context, pid int, logicalDirection int) (string, string) {
	pageNumber, offset, entries := mmu.ParseLogicalDirection(pid, logicalDirection)

	retrievePageCacheData := &cache.RetrievePageCacheData{
		Pid:        pid,
		PageNumber: pageNumber,
	}
	if cacheResult, cacheEntry := mmu.cache.RetrievePage(retrievePageCacheData); cacheResult == enum.CacheHitResult {
		physicalDirection := fmt.Sprintf("%d%d", cacheEntry.FrameNumber, offset)
		readByte := cacheEntry.Data[offset]
		return physicalDirection, readByte
	}

	var physicalDirection string
	retrieveFrameTlbData := &tlb.RetrieveFrameTlbData{
		Pid:        pid,
		PageNumber: pageNumber,
	}
	if tlbResult, tlbFrame := mmu.tlb.RetrieveFrame(retrieveFrameTlbData); tlbResult == enum.TlbHitResult {
		physicalDirection = fmt.Sprintf("%d%d", tlbFrame, offset)
		return physicalDirection, ""
	}

	// Llama a la memoria pidiendo la tabla de paginas

	// Con esa tabla de paginas obtiene el frame y llama a la memoria para leer esa direccion fisica

	getFrameRequest := &dto.GetFrameRequest{
		PID:              pid,
		PageNumber:       pageNumber,
		Entries:          entries,
		Offset:           offset,
		LogicalDirection: logicalDirection,
	}
	resp := mmu.getFrame(ctx, getFrameRequest)

	// Actualiza la TLB y la Caché
	newTlbEntry := tlb.TranslationLookAsideBufferEntry{
		PID:         pid,
		PageNumber:  pageNumber,
		FrameNumber: resp,
		LeastUsed:   time.Now(),
		InsertedAt:  time.Now(),
	}
	mmu.tlb.ReceiveEntry(newTlbEntry)

	//newCacheEntry := cache.PageCacheEntry{}

	physicalDirection = fmt.Sprintf("%d%d", resp, offset)
	return physicalDirection, ""
}

func (mmu *MemoryManagementUnit) buildEntryByLevel(entriesPerPage, numberOfLevels, pageNumber, entryIndex int) int {
	aux := math.Floor(float64(pageNumber/entriesPerPage ^ (numberOfLevels - entryIndex)))
	return int(aux) % entriesPerPage
}

func (mmu *MemoryManagementUnit) getFrame(ctx context.Context, req *dto.GetFrameRequest) int {
	request := &dto.PidDto{PID: req.PID}
	pageTableInfo, err := mmu.memoryRepository.GetPagesInfo(ctx, request)
	if err != nil {
		shared.Logger().Error(fmt.Sprintf("Error retrieving page table info for PID: %d", req.PID))
		return -1
	}

	for _, pageEntry := range pageTableInfo.PageEntries {
		if mmu.pathMatches(pageEntry.Path, req.Entries) {
			// Verificar que la página esté presente en memoria
			if !pageEntry.Present {
				shared.Logger().Warn("Page fault: Page not present in memory for PID %d, path %v", req.PID, req.Entries)
				return -1 // Page fault - la página no está en memoria
			}

			shared.Logger().Debug("Found frame %d for PID %d, path %v", pageEntry.Frame, req.PID, req.Entries)
			return pageEntry.Frame
		}
	}

	// Si no se encontró la página, es un error
	shared.Logger().Error("Page not found for PID %d, path %v", req.PID, req.Entries)
	return -1
}

func (mmu *MemoryManagementUnit) pathMatches(path1, path2 []int) bool {
	if len(path1) != len(path2) {
		return false
	}

	for i := range path1 {
		if path1[i] != path2[i] {
			return false
		}
	}
	return true
}
