package contracts

type ReadMemoryRequest struct {
	Address string `json:"address"`
	Size    int    `json:"size"`
}

type ReadMemoryResponse struct {
	Value string `json:"value"`
}

type WriteMemoryRequest struct {
	Address string `json:"address"`
	Value   string `json:"value"`
}

type GetFrameRequest struct {
	PID              int   `json:"pid"`
	PageNumber       int   `json:"page_number"`
	Entries          []int `json:"entries"`
	Offset           int   `json:"offset"`
	LogicalDirection int   `json:"logical_direction"`
}

type GetFrameResponse struct {
	FrameNumber int `json:"frame_number"`
}
