package enum

type CacheResult struct {
	Value string
}

var (
	CacheMissResult = CacheResult{"CACHE_MISS"}
	CacheHitResult  = CacheResult{"CACHE_HIT"}
)
