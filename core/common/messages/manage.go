package msg

// [msg.manage] User Create / Modify / Delete
type UserInfo struct {
	ID         string `json:"id"`
	Project    string `json:"project"`
	Name       string `json:"name"`
	Hash       string `json:"hash"`
	Type       string `json:"type"`
	Credit     string `json:"credit"`
	Activation string `json:"activation"`
	Status     string `json:"status"`
}

// [msg.manage] Credit Update
type UserCredits struct {
	ID      string `json:"id"`
	Project string `json:"project"`
	Credit  string `json:"credit"`
	Status  string `json:"status"`
}

// [msg.manage] User Access
type UserAccess struct {
	ID        string `json:"id"`
	Project   string `json:"project"`
	IpAddress string `json:"ip_address"`
	TimeStamp string `json:"time_stamp"`
	Status    string `json:"status"`
}
