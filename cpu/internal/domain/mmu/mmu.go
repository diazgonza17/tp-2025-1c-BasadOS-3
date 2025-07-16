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

var MMU *MemoryManagementUnit

func RetrieveMMU() *MemoryManagementUnit {
	if MMU == nil {
		MMU = memoryManagementUnitFactory()
	}
	return MMU
}

func memoryManagementUnitFactory() *MemoryManagementUnit {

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

func (mmu *MemoryManagementUnit) ReadByteByDirection(ctx context.Context, pid int, logicalDirection int) (int, int, string) {
	pageNumber, offset, entries := mmu.parseLogicalDirection(logicalDirection)

	// 1. Verifica si la cache tiene la info
	retrievePageCacheData := &cache.RetrievePageCacheData{
		Pid:        pid,
		PageNumber: pageNumber,
	}
	if cacheResult, cacheEntry := mmu.cache.RetrievePage(retrievePageCacheData); cacheResult == enum.CacheHitResult {
		readByte := cacheEntry.Data[offset]
		return cacheEntry.FrameNumber, offset, readByte
	}

	// 2. Verifica si la tlb tiene la info de la tabla de proceso
	retrieveFrameTlbData := &tlb.RetrieveFrameTlbData{
		Pid:        pid,
		PageNumber: pageNumber,
	}
	if tlbResult, tlbFrame := mmu.tlb.RetrieveFrame(retrieveFrameTlbData); tlbResult == enum.TlbHitResult {
		return tlbFrame, offset, ""
	}

	// 3. Va a la memoria a buscar toda la info y obtiene el frame
	getFrameRequest := &dto.GetFrameRequest{
		PID:        pid,
		PageNumber: pageNumber,
		Entries:    entries,
	}
	frame := mmu.getFrame(ctx, getFrameRequest)

	// Actualiza la TLB
	newTlbEntry := &tlb.TranslationLookAsideBufferEntry{
		PID:         pid,
		PageNumber:  pageNumber,
		FrameNumber: frame,
		LeastUsed:   time.Now(),
		InsertedAt:  time.Now(),
	}
	mmu.tlb.ReceiveEntry(newTlbEntry)

	// Actualiza la Cache
	// TODO: Implementar

	//newCacheEntry := cache.PageCacheEntry{}
	return frame, offset, ""
}

func (mmu *MemoryManagementUnit) WriteByteByDirection(ctx context.Context, pid int, logicalDirection int, content string) (int, int, error) {
	pageNumber, offset, entries := mmu.parseLogicalDirection(logicalDirection)

	// 1. Verifica si la info esta en la cache
	retrievePageCacheData := &cache.RetrievePageCacheData{
		Pid:        pid,
		PageNumber: pageNumber,
	}
	if cacheResult, cacheEntry := mmu.cache.RetrievePage(retrievePageCacheData); cacheResult == enum.CacheHitResult {
		cacheEntry.Update(content, offset)
		return cacheEntry.FrameNumber, offset, nil
	}

	// 2. Verifica si la tlb tiene la info de la tabla de proceso
	retrieveFrameTlbData := &tlb.RetrieveFrameTlbData{
		Pid:        pid,
		PageNumber: pageNumber,
	}
	if tlbResult, tlbFrame := mmu.tlb.RetrieveFrame(retrieveFrameTlbData); tlbResult == enum.TlbHitResult {
		return tlbFrame, offset, nil
	}

	// 3. Obtiene la info de frame a la memoria
	getFrameRequest := &dto.GetFrameRequest{
		PID:        pid,
		PageNumber: pageNumber,
		Entries:    entries,
	}
	frame := mmu.getFrame(ctx, getFrameRequest)

	return frame, offset, nil
}

func (mmu *MemoryManagementUnit) parseLogicalDirection(logicalDirection int) (pageNum int, offset int, entries []int) {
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

func (mmu *MemoryManagementUnit) buildEntryByLevel(entriesPerPage, numberOfLevels, pageNumber, entryIndex int) int {
	exponent := numberOfLevels - entryIndex - 1
	divisor := int(math.Pow(float64(entriesPerPage), float64(exponent)))
	if divisor == 0 {
		return 0
	}

	return (pageNumber / divisor) % entriesPerPage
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

func (mmu *MemoryManagementUnit) FlushCaches(pid int) {
	mmu.tlb.FlushByPID(pid)
	mmu.cache.FlushByPID(pid)
}
