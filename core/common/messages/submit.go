package msg

// [msg.submit] Start
type SubmitStart struct {
	ID          string  `json:"id"`
	Project     string  `json:"project"`
	Path        string  `json:"path"`
	FileName    string  `json:"file_name"`
	Type        string  `json:"type"`
	ServerInfo  string  `json:"server"`
	AutoExecute string  `json:"auto_start"`
	Args        EnvArgs `json:"args"`
	Status      string  `json:"status"`
}

// [msg.submit] Stop
type SubmitStop struct {
	ID      string `json:"id"`
	Project string `json:"project"`
	Status  string `json:"status"`
}

// [msg.submit] Complete
type SubmitComplete struct {
	ID      string `json:"id"`
	Project string `json:"project"`
	Status  string `json:"status"`
}

// [msg.submit] Cancel
type SubmitCancel struct {
	ID      string `json:"id"`
	Project string `json:"project"`
	Status  string `json:"status"`
}

// [msg.submit] Submit Error
type SubmitError struct {
	ID      string `json:"id"`
	Project string `json:"project"`
	Status  string `json:"status"`
	LogPath string `json:"log_path"`
}

// [msg.submit] Restart
type SubmitReStart struct {
	ID          string `json:"id"`
	Project     string `json:"project"`
	AutoExecute string `json:"auto_start"`
	Status      string `json:"status"`
}

// [msg.submit] Pause
type SubmitPause struct {
	ID      string `json:"id"`
	Project string `json:"project"`
	Status  string `json:"status"`
}

// [msg.submit] Resume
type SubmitResume struct {
	ID          string `json:"id"`
	Project     string `json:"project"`
	AutoExecute string `json:"auto_start"`
	Status      string `json:"status"`
}

// [msg.submit] Rate
type SubmitRate struct {
	ID      string `json:"id"`
	Project string `json:"project"`
	Tno     string `json:"t_no"`
	Rate    string `json:"rate"`
	Speed   string `json:"speed"`
	Status  string `json:"status"`
}

// [msg.submit] Image Push
type ImageInfo struct {
	Tno      string `json:"t_no"`
	ID       string `json:"id"`
	Project  string `json:"project"`
	Path     string `json:"path"`
	FileName string `json:"file_name"`
}
