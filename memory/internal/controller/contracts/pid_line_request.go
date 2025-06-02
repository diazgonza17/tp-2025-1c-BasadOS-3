package contracts

type PIDLineRequest struct {
	Line int `json:"line"`
	*PIDRequest
}
