package dto

type RegisterCpuRequest struct {
	Ip   string `json:"ip"`
	Port int    `json:"port"`
}
