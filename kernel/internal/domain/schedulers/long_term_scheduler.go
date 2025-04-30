package schedulers

func newLongTermScheduler(
	newsChannel chan *dto.SchedulerNew,
	newProcessQueue,
	exitProcessQueue,
	suspReadyQueue []*entity.PCB,
) *LongTermScheduler {

	return &LongTermScheduler{}
}

type LongTermScheduler struct {
	newsChan         chan *dto.SchedulerNew
	newProcessQueue  []*entity.PCB
	exitProcessQueue []*entity.PCB
	susReadyQueue    []*entity.PCB
}

func (scheduler *LongTermScheduler) Execute() error {
	return nil
}

func (scheduler *LongTermScheduler) Listen() {

}
