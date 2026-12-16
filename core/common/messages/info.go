package msg

// [msg.info] New Question
type Alter_QnA struct {
	ID      string `json:"id"`
	Project string `json:"project"`
	Status  string `json:"status"`
}
