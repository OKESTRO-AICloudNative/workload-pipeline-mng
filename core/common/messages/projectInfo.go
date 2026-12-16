package msg

// [msg.manage] Project Create / Modify / Delete
type ProjectInfo struct {
	Name       string `json:"name"`
	StartTime  string `json:"start_time"`
	EndTime    string `json:"end_time"`
	Timeout    string `json:"timeout"`
	Activation string `json:"activation"`
	Resources  string `json:"resources"`
	Status     string `json:"status"`
}
