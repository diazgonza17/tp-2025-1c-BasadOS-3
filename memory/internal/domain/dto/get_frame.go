package dto

type GetFrameDto struct {
	*PidDto
	PageNumber int   `json:"page_number"`
	Entries    []int `json:"entries"`
	Offset     int   `json:"offset"`
}

type FrameDto struct {
	Frame int `json:"frame"`
}
