package contracts

type RegisterCpuRequest struct {
	Name string `json:"cpu_name"`
	Ip   string `json:"ip"`
	Port int    `json:"port"`
}
