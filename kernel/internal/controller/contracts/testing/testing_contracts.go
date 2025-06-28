package testing

type BasicExecutionData struct {
	PID                  int    `json:"pid"`
	PC                   int    `json:"pc"`
	InstructionsFileName string `json:"instructions_file_name"`
	Size                 int    `json:"size"`
}
type InyectReadyProcess struct {
	*BasicExecutionData
}

type InyectNewProcess struct {
	*BasicExecutionData
}
