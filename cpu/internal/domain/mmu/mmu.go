package mmu

import (
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/cache"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/tlb"
	"math"
)

func MemoryManagementUnitFactory() *MemoryManagementUnit {
	return newMmu(
		cache.PageCacheFactory(),
		tlb.TranslationLookAsideBufferFactory(),
	)
}

func newMmu(pageCache *cache.PageCache, tlb *tlb.TranslationLookAsideBuffer) *MemoryManagementUnit {
	return &MemoryManagementUnit{
		cache: pageCache,
		tlb:   tlb,
	}
}

type MemoryManagementUnit struct {
	cache *cache.PageCache
	tlb   *tlb.TranslationLookAsideBuffer
}

func (mmu *MemoryManagementUnit) Translate(pid int, logicalDirection int) string {
	cpuConfig := shared.GetCpuConfig()
	numberOfLevels := cpuConfig.NumberOfLevels
	entriesPerPage := cpuConfig.EntriesPerPage
	pageSize := cpuConfig.PageSize

	entries := make([]int, numberOfLevels)
	pageNumber := int(math.Floor(float64(logicalDirection / pageSize)))
	offset := logicalDirection % pageSize

	for entryIndex := range entries {
		entries[entryIndex] = mmu.buildEntryByLevel(entriesPerPage, numberOfLevels, pageNumber, entryIndex)
	}

	// Falta el llamado a la cache de paginas

	tlbReqData := &tlb.TranslateTlbData{
		Pid:        pid,
		Entries:    entries,
		PageNumber: pageNumber,
		Offset:     offset,
	}
	if tlbResult, tlbPhysicalDir := mmu.tlb.Translate(tlbReqData); tlbResult != enum.TlbMissResult {
		return tlbPhysicalDir // Retorna la direccion logica
	}

	// Llama a la memoria pidiendo las paginas de ese proceso

	// Ultimo paso: Actualiza la tlb y la cache
	return ""
}

func (mmu *MemoryManagementUnit) buildEntryByLevel(entriesPerPage, numberOfLevels, pageNumber, entryIndex int) int {
	aux := math.Floor(float64(pageNumber/entriesPerPage ^ (numberOfLevels - entryIndex)))
	return int(aux) % entriesPerPage
}
