package contracts

type ReadMemoryRequest struct {
	Address string `json:"address"`
}

type ReadMemoryResponse struct {
	Value string `json:"value"`
}

type WriteMemoryRequest struct {
	Address string `json:"address"`
	Value   string `json:"value"`
}
