package httpmessages

type HandshakeMessage struct {
	Name string `json:"name"`
	IP   string `json:"ip"`
	Port int    `json:"port"`
}
