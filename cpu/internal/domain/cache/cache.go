package cache

import (
	"context"
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/dto"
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
		shared.Logger().Info(fmt.Sprintf("## PID: %d - Cache Miss - Pagina: %d", reqData.Pid, reqData.PageNumber))
		return enum.CacheMissResult, nil
	}

	for i := range cache.entries {
		entry := cache.entries[i]
		if (*entry).PID == reqData.Pid && (*entry).PageNumber == reqData.PageNumber {
			(*entry).UseBit = true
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

func (cache *PageCache) hasSpace() bool {
	count := 0
	for i := range cache.entries {
		if cache.entries[i] != nil {
			count++
			if count >= cache.capacity {
				return false
			}
		}
	}
	return true
}

func (cache *PageCache) ReceiveEntry(newEntry *PageCacheEntry) {
	defer shared.Logger().Info(fmt.Sprintf("## PID: %d - Cache Add - Pagina: %d", newEntry.PID, newEntry.PageNumber))
	newEntry.UseBit = true
	newEntry.Inserted = time.Now()

	if cache.hasSpace() {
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
	if entries == 0 {
		return
	}
	for {
		idx := cache.clockHand % entries
		if !cache.entries[idx].UseBit {
			if cache.entries[idx].ModifiedBit {
				cache.WritePageInMemory(cache.entries[idx])
			}
			cache.entries[idx] = newEntry
			cache.clockHand = (idx + 1) % entries
			return
		}
		cache.entries[idx].UseBit = false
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
				if !(*entry).UseBit && !(*entry).ModifiedBit { // no esta usada ni modificada
					cache.entries[idx] = newEntry
					cache.clockHand = (idx + 1) % entries
					return
				}

				(*entry).UseBit = false
				continue
			}

			if !(*entry).UseBit && (*entry).ModifiedBit { //no esta usada
				cache.WritePageInMemory(cache.entries[idx])
				cache.entries[idx] = newEntry
				cache.clockHand = (idx + 1) % entries
				return
			}

			if (*entry).UseBit && !(*entry).ModifiedBit { // No esta modificada y por eso no se escribe en memoria
				cache.entries[idx] = newEntry
				cache.clockHand = (idx + 1) % entries
				return
			}

			if (*entry).UseBit && (*entry).ModifiedBit { // Usada y modificada
				cache.WritePageInMemory(cache.entries[idx])
				cache.entries[idx] = newEntry
				cache.clockHand = (idx + 1) % entries
				return
			}
		}
	}
}

func (cache *PageCache) FlushByPID(pid int) {
	validEntries := make([]*PageCacheEntry, 0, cache.capacity)

	for _, entry := range cache.entries {
		if entry != nil && entry.PID != pid {
			validEntries = append(validEntries, entry)
		}
	}

	cache.entries = validEntries
}

func (cache *PageCache) WritePageInMemory(entry *PageCacheEntry) {
	defer shared.Logger().Info(fmt.Sprintf("## PID: %d - Memory Update - Pagina: %d - Frame: %d", entry.PID, entry.PageNumber, entry.FrameNumber))
	ctx := context.Background()
	writeRequest := &dto.WriteMemoryRequest{
		PidDto:  &dto.PidDto{PID: entry.PID},
		Frame:   entry.FrameNumber,
		Content: entry.Data,
	}
	_ = cache.memoryRepository.WriteMemory(ctx, writeRequest)
}
