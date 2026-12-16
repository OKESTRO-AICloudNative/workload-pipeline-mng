package msg

// [msg.execution] Request from Front
type ExecutionRequest struct {
	ID      string `json:"id"`
	Project string `json:"project"`
	Status  string `json:"status"`
}

// [msg.execution] Request to DeployManager
type ReqExecution struct {
	Tno      string `json:"t_no"`
	ID       string `json:"id"`
	Project  string `json:"project"`
	ImageTag string `json:"image_tag"`
}

// [msg.execution] Cancel from Front
type ExecutionCancel struct {
	ID      string `json:"id"`
	Project string `json:"project"`
	Status  string `json:"status"`
	Tno     int    `json:"t_no"`
}
