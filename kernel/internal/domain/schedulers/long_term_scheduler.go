package schedulers

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/dto"
	"github.com/sisoputnfrba/tp-golang/kernel/internal/domain/entity"
)

func NewLongTermScheduler(
	newsChannel chan dto.SchedulerNew,
	newProcessQueue,
	exitProcessQueue,
	susReadyQueue []*entity.PCB,
) *LongTermScheduler {
	return &LongTermScheduler{
		newsChannel:      newsChannel,
		newProcessQueue:  newProcessQueue,
		exitProcessQueue: exitProcessQueue,
		susReadyQueue:    susReadyQueue,
	}
}

type LongTermScheduler struct {
	newsChannel      chan dto.SchedulerNew
	newProcessQueue  []*entity.PCB
	exitProcessQueue []*entity.PCB
	susReadyQueue    []*entity.PCB
	strategy         SchedulerStrategy
}

func (scheduler *LongTermScheduler) Listen() {
	for news := range scheduler.newsChannel {
		fmt.Print()
		fmt.Printf("New message received: %s\n", news)
	}
}
