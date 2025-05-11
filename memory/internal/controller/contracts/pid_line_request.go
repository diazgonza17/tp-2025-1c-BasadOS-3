package contracts

type PIDLineRequest struct {
	PID     string `json:"pid"`
	LineNum int    `json:"line_num"`
}
