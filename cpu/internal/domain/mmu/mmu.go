package mmu

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/controller/contracts"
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

func (mmu *MemoryManagementUnit) ReadByteByDirection(ctx context.Context, pid int, logicalDirection int) (int, int, string, enum.CacheResult) {
	pageNumber, offset, entries := mmu.parseLogicalDirection(logicalDirection)

	// 1. Verifica si la cache tiene la info
	retrievePageCacheData := &cache.RetrievePageCacheData{
		Pid:        pid,
		PageNumber: pageNumber,
	}
	if cacheResult, cacheEntry := mmu.cache.RetrievePage(retrievePageCacheData); cacheResult == enum.CacheHitResult {
		readByte := cacheEntry.Data[:offset]
		return cacheEntry.FrameNumber, offset, readByte, cacheResult
	}

	// 2. Verifica si la tlb tiene la info de la tabla de proceso
	retrieveFrameTlbData := &tlb.RetrieveFrameTlbData{
		Pid:        pid,
		PageNumber: pageNumber,
	}
	if tlbResult, tlbFrame := mmu.tlb.RetrieveFrame(retrieveFrameTlbData); tlbResult == enum.TlbHitResult {
		return tlbFrame, offset, "", enum.CacheMissResult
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
	req := &contracts.ReadMemoryRequest{
		PidDto: &dto.PidDto{
			PID: pid,
		},
		Frame:  frame,
		Offset: offset,
		Size:   shared.GetCpuConfig().PageSize,
	}

	readResponse, err := mmu.memoryRepository.ReadMemory(ctx, req)
	if err != nil {
		return frame, offset, "", enum.CacheMissResult
	}

	newCacheEntry := &cache.PageCacheEntry{
		PID:         pid,
		PageNumber:  pageNumber,
		FrameNumber: frame,
		Data:        readResponse.Content,
		UseBit:      true,
		ModifiedBit: false,
		LeastUsed:   time.Time{},
		Inserted:    time.Time{},
	}

	mmu.cache.ReceiveEntry(newCacheEntry)
	return frame, offset, "", enum.CacheMissResult
}

func (mmu *MemoryManagementUnit) WriteByteByDirection(ctx context.Context, pid int, logicalDirection int, content string) (int, int, enum.CacheResult, error) {
	pageNumber, offset, entries := mmu.parseLogicalDirection(logicalDirection)

	// 1. Verifica si la info esta en la cache
	retrievePageCacheData := &cache.RetrievePageCacheData{
		Pid:        pid,
		PageNumber: pageNumber,
	}
	if cacheResult, cacheEntry := mmu.cache.RetrievePage(retrievePageCacheData); cacheResult == enum.CacheHitResult {
		cacheEntry.Update(content, offset)
		return cacheEntry.FrameNumber, offset, cacheResult, nil
	}

	// 2. Verifica si la tlb tiene la info de la tabla de proceso
	retrieveFrameTlbData := &tlb.RetrieveFrameTlbData{
		Pid:        pid,
		PageNumber: pageNumber,
	}
	if tlbResult, tlbFrame := mmu.tlb.RetrieveFrame(retrieveFrameTlbData); tlbResult == enum.TlbHitResult {
		return tlbFrame, offset, enum.CacheMissResult, nil
	}

	// 3. Obtiene la info de frame a la memoria
	getFrameRequest := &dto.GetFrameRequest{
		PID:        pid,
		PageNumber: pageNumber,
		Entries:    entries,
	}
	frame := mmu.getFrame(ctx, getFrameRequest)

	newTlbEntry := &tlb.TranslationLookAsideBufferEntry{
		PID:         pid,
		PageNumber:  pageNumber,
		FrameNumber: frame,
		LeastUsed:   time.Now(),
		InsertedAt:  time.Now(),
	}
	mmu.tlb.ReceiveEntry(newTlbEntry)

	req := &contracts.ReadMemoryRequest{
		PidDto: &dto.PidDto{
			PID: pid,
		},
		Frame:  frame,
		Offset: offset,
		Size:   shared.GetCpuConfig().PageSize,
	}

	readResponse, err := mmu.memoryRepository.ReadMemory(ctx, req)
	if err != nil {
		return frame, offset, enum.CacheMissResult, nil
	}

	newCacheEntry := &cache.PageCacheEntry{
		PID:         pid,
		PageNumber:  pageNumber,
		FrameNumber: frame,
		Data:        readResponse.Content,
		UseBit:      true,
		ModifiedBit: false,
		LeastUsed:   time.Time{},
		Inserted:    time.Time{},
	}

	mmu.cache.ReceiveEntry(newCacheEntry)

	return frame, offset, enum.CacheMissResult, nil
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
	memoryResult, err := mmu.memoryRepository.GetFrame(ctx, req)
	if err != nil {
		shared.Logger().Error(fmt.Sprintf("Error retrieving page table info for PID: %d", req.PID))
		return -1
	}

	shared.Logger().Info(fmt.Sprintf("PID: %d - OBTENER MARCO - Página: %d - Marco: %d", req.PID, req.PageNumber, memoryResult.Frame))

	shared.Logger().ScreenLogger().Error(fmt.Sprintf("Page not found for PID %d, path %v", req.PID, req.Entries))
	return memoryResult.Frame
}

func (mmu *MemoryManagementUnit) SaveCacheData(pid int) {
	mmu.cache.FlushByPID(pid)
}

func (mmu *MemoryManagementUnit) FlushCaches(pid int) {
	mmu.tlb.FlushByPID(pid)
	mmu.cache.FlushByPID(pid)
}
