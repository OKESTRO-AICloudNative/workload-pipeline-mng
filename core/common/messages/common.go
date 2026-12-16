package msg

type ServiceManagerMsg struct {
	ID      string `json:"id"`
	Project string `json:"project"`
	Tno     string `json:"t_no"`
	EOE     string `json:"end_of_execution"`
}

// [msg.common] Response
type ResponseMessage struct {
	Status string `json:"status"`
	Value  string `json:"value"`
	Msg    string `json:"msg"`
}

// [msg.common] Receive Message
type RecvMessage struct {
	Status string `json:"status" binding:"required"`
}

type FinalMessage struct {
	ID      string `json:"id"`
	Project string `json:"project"`
	Tno     string `json:"t_no"`
	Status  string `json:"status"`
}
