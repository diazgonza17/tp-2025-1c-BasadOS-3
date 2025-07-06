package cache

import (
	"github.com/sisoputnfrba/tp-golang/cpu/cmd/shared"
	"strings"
)

func PageCacheFactory() *PageCache {
	return newPageCache()
}

func newPageCache() *PageCache {
	config := shared.GetCpuConfig()

	return &PageCache{
		entries:     make([]PageCacheEntry, 0, config.CacheEntries),
		capacity:    config.CacheEntries,
		replacement: strings.ToUpper(config.CacheReplacement),
	}
}

type PageCache struct {
	entries     []PageCacheEntry
	capacity    int
	replacement string
}

func (tlb *PageCache) RetrievePage(pageNumber int) string {
	// chequear numero de entradas de la config, si es 0 esta deshabilitada

	return ""
}
