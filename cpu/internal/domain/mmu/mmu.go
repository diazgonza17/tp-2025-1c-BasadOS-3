package mmu

import (
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/cache"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/tlb"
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

func (mmu *MemoryManagementUnit) Translate(logicDirection int) string {
	// Calculo nro pagina

	tlbResult, _ := mmu.tlb.Translate(logicDirection)
	if tlbResult == enum.TlbMissResult {
		// TODO: No hay tlb o fallo --> loggear y seguir
	}

	//TODO: luego de consultarle a la memoria la direccion pasarsela a TLB "receiveEntry"

	//pageSize := shared.GetCpuConfig().PageSize
	//numberOfLevels := shared.GetCpuConfig().NumberOfLevels

	//pageNumber := logicDirection / pageSize
	//displacement := logicDirection % pageSize
	//
	//entries := make([]int, numberOfLevels)
	//divisor := 1
	//
	//for x := 1; x <= numberOfLevels; x++ {
	//	exp := math.Pow(float64(entriesPerTable))
	//}

	// Calculo el desplazamiento
	// Calculo la entrada del nivel "x"
	return ""
}
