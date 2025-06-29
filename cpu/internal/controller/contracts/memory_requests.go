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
