package cache

import "time"

type PageCacheEntry struct {
	PageNumber  int
	FrameNumber int
	LeastUsed   time.Time
	Inserted    time.Time
}
