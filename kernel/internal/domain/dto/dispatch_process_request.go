package dto

type DispatchProcessRequest struct {
	PID                         int    `json:"pid"`
	PC                          int    `json:"pc"`
	ProcessInstructionsFileName string `json:"process_file_name"`
}
