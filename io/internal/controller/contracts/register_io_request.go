package contracts

type RegisterIoRequest struct {
	Name             string `json:"name"`
	Ip               string `json:"ip"`
	Port             int    `json:"port"`
	ShouldDisconnect bool   `json:"should_disconnect"`
}
