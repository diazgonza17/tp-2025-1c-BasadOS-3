package httpmessages

type PingMessage struct {
	Message string `json:"message"`
	From    string `json:"from"`
	To      string `json:"to"`
}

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
