package dto

type GetFrameRequest struct {
	PID              int   `json:"pid"`
	PageNumber       int   `json:"page_number"`
	Entries          []int `json:"entries"`
	Offset           int   `json:"offset"`
	LogicalDirection int   `json:"logical_direction"`
}
