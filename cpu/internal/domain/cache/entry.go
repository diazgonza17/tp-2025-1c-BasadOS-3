package cache

import "time"

type PageCacheEntry struct {
	PID         int
	PageNumber  int
	FrameNumber int
	Data        string
	UseBit      bool
	ModifiedBit bool
	LeastUsed   time.Time
	Inserted    time.Time
}

func (entry *PageCacheEntry) Update(content string, offset int) {
	//	aux := entry.Data[offset:] + content //+ entry.Data[:offset] //todo: agregar validacion de que lo pise
	entry.Data = content
	entry.ModifiedBit = true
	entry.LeastUsed = time.Now()
}
