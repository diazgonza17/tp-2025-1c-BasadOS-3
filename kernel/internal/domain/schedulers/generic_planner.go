package schedulers

type Planner interface {
	Execute() error
}
