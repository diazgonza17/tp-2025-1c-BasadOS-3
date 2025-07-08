package cache

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/cpu/internal/domain/enum"
	"strings"
)

type RetrievePageCacheData struct {
	Pid        int
	PageNumber int
}

func PageCacheFactory() *PageCache {
	config := shared.GetCpuConfig()

	entries := make([]PageCacheEntry, 0, config.CacheEntries)
	capacity := config.CacheEntries
	replacement := strings.ToUpper(config.CacheReplacement)

	return newPageCache(entries, capacity, replacement)
}

func newPageCache(entries []PageCacheEntry, capacity int, replacement string) *PageCache {

	return &PageCache{
		entries:     entries,
		capacity:    capacity,
		replacement: replacement,
	}
}

type PageCache struct {
	entries     []PageCacheEntry
	capacity    int
	replacement string
}

func (cache *PageCache) RetrievePage(reqData *RetrievePageCacheData) (enum.CacheResult, *PageCacheEntry) {
	if shared.GetCpuConfig().CacheEntries == 0 {
		return enum.CacheMissResult, nil
	}

	for i := range cache.entries {
		entry := &cache.entries[i]
		if entry.PID == reqData.Pid && entry.PageNumber == reqData.PageNumber {
			shared.Logger().Info(
				fmt.Sprintf("## PID: %d - Cache Hit - Pagina: %d", entry.PID, entry.PageNumber),
			)
			return enum.CacheHitResult, entry
		}
	}

	shared.Logger().Info(
		fmt.Sprintf("## PID: %d - Cache Miss - Pagina: %d", reqData.Pid, reqData.PageNumber))

	return enum.CacheMissResult, nil
}
