package schedulers

type Scheduler interface {
	Execute() error
	Listen()
}
