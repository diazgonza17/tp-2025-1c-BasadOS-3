package dto

type DumpFinalizationMessage struct {
	*PidDto
	Success bool `json:"success"`
}
