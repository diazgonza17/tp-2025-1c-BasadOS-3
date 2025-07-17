package dto

type ExecutionBasicData struct {
	*PidDto
	PC int `json:"pc"`
}
