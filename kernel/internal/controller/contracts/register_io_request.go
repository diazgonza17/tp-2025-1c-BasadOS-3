package contracts

type RegisterIoRequest struct {
	Ip   string `json:"ip"`
	Port int    `json:"port"`
}
