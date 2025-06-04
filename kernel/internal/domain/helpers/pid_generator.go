package helpers

import "time"

func GeneratePIDByTimeAndBasePID(pid int) int {
	now := time.Now()
	return pid + now.Minute() + now.Second()
}

func GeneratePIDByTime() int {
	now := time.Now()
	return now.Minute() + now.Second()
}
