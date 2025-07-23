package helpers

import (
	"sync"
	"time"
)

var seed = 0
var mu = &sync.Mutex{}

func GeneratePIDByTimeAndBasePID(pid int) int {
	now := time.Now()
	return pid + now.Minute() + now.Second()
}

func GenerateIncrementalPID() int {
	mu.Lock()
	defer func() {
		seed++
		mu.Unlock()
	}()
	return seed
}

func GeneratePIDByTime() int {
	now := time.Now()
	return now.Minute() + now.Second()
}
