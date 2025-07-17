package dto

type WriteMemoryRequest struct {
	*PidDto
	Frame   int    `json:"frame"`
	Offset  int    `json:"offset"`
	Content string `json:"content"`
}
