package contracts

type IoOperationRequest struct {
	PID               int `json:"pid"`
	TimeInMiliseconds int `json:"time"`
}
