package httpmessages

type PingMessage struct {
	Message string `json:"message"`
	From    string `json:"from"`
	To      string `json:"to"`
}
