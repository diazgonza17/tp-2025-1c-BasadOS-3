package cache

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/enum"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/repository"
	"strings"
	"time"
)

type RetrievePageCacheData struct {
	Pid        int
	PageNumber int
}

func PageCacheFactory() *PageCache {
	config := shared.GetCpuConfig()
	entries := make([]*PageCacheEntry, 0, config.CacheEntries)
	capacity := config.CacheEntries
	replacement := strings.ToUpper(config.CacheReplacement)
	memoryRepository := repository.MemoryRepositoryFactory()

	return newPageCache(entries, capacity, replacement, memoryRepository)
}

func newPageCache(entries []*PageCacheEntry, capacity int, replacement string, memoryRepo *repository.MemoryRepository) *PageCache {
	return &PageCache{
		entries:          entries,
		capacity:         capacity,
		replacement:      replacement,
		memoryRepository: memoryRepo,
	}
}

type PageCache struct {
	entries          []*PageCacheEntry
	capacity         int
	replacement      string
	clockHand        int
	memoryRepository *repository.MemoryRepository
}

func (cache *PageCache) RetrievePage(reqData *RetrievePageCacheData) (enum.CacheResult, *PageCacheEntry) {
	if shared.GetCpuConfig().CacheEntries == 0 {
		return enum.CacheMissResult, nil
	}

	for i := range cache.entries {
		entry := cache.entries[i]
		if (*entry).PID == reqData.Pid && (*entry).PageNumber == reqData.PageNumber {
			(*entry).useBit = true
			shared.Logger().Info(
				fmt.Sprintf("## PID: %d - Cache Hit - Pagina: %d", (*entry).PID, (*entry).PageNumber),
			)
			return enum.CacheHitResult, entry
		}
	}

	shared.Logger().Info(
		fmt.Sprintf("## PID: %d - Cache Miss - Pagina: %d", reqData.Pid, reqData.PageNumber))

	return enum.CacheMissResult, nil
}

func (cache *PageCache) ReceiveEntry(newEntry *PageCacheEntry) {
	newEntry.useBit = true
	newEntry.Inserted = time.Now()

	if len(cache.entries) < cache.capacity {
		cache.entries = append(cache.entries, newEntry)
		return
	}
	switch strings.ToUpper(cache.replacement) {
	case "CLOCK-M":
		cache.replaceByClockM(newEntry)
	case "CLOCK":
		cache.replaceByClock(newEntry)
	default:
		cache.replaceByClock(newEntry)
	}
}

func (cache *PageCache) replaceByClock(newEntry *PageCacheEntry) {
	entries := len(cache.entries)
	for {
		idx := cache.clockHand % entries
		if !cache.entries[idx].useBit {
			if cache.entries[idx].modifiedBit {
				// TODO: Implementar ir a la memoria para guardar el contenido antes de remplazar la pagina
			}
			cache.entries[idx] = newEntry
			cache.clockHand = (idx + 1) % entries
			return
		}
		cache.entries[idx].useBit = false
		cache.clockHand = (idx + 1) % entries
	}
}

func (cache *PageCache) replaceByClockM(newEntry *PageCacheEntry) {
	entries := len(cache.entries)
	for pass := 0; pass < 2; pass++ {
		for i := 0; i < entries; i++ {
			idx := (cache.clockHand + 1) % entries
			entry := &cache.entries[idx]

			if pass == 0 {
				if !(*entry).useBit && !(*entry).modifiedBit { // no esta usada ni modificada
					cache.entries[idx] = newEntry
					cache.clockHand = (idx + 1) % entries
					return
				}

				(*entry).useBit = false
				continue
			}

			if !(*entry).useBit && (*entry).modifiedBit { //no esta usada
				//writeFrameRequest := &dto.WriteFrameRequest{}
				//cache.writeFrame(ctx, writeFrameRequest)
				// TODO: antes de reemplazar, escribir la pagina modificada en memoria
				cache.entries[idx] = newEntry
				cache.clockHand = (idx + 1) % entries
				return
			}

		}
	}
}

func (cache *PageCache) FlushByPID(pid int) {
	for i := range cache.entries {
		if cache.entries[i].PID == pid {
			cache.entries[i] = nil
		}
	}
}

//func (cache *PageCache) writeFrame(ctx context.Context, req *dto.WriteFrameRequest) {
//	cache.memoryRepository.
//}

//todo: implementar algoritmos desde mmu
