package dgg

type User struct {
	Id       uint     `json:"id"`
	Nick     string   `json:"nick"`
	Roles    []string `json:"roles"`
	Features []string `json:"features"`
}

type NamesMessage struct {
	Users           []User `json:"users"`
	ConnectionCount uint   `json:"connectioncount"`
}

type NewMessage struct {
	Nick    string `json:"nick"`
	Message string `json:"data"`
}

type HistoryMessage []string
