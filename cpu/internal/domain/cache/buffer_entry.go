package cache

import "time"

type PageCacheEntry struct {
	PID         int
	PageNumber  int
	FrameNumber int
	Data        []string
	LeastUsed   time.Time
	Inserted    time.Time
}
