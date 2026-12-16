package msg

type RuntimeArgs struct {
	Language        string `json:"language"`
	LangVersion     string `json:"lang_version"`
	BaseImage       string `json:"baseimage"`
	InstallPackages string `json:"install_packages"`
}

type WorkPathArgs struct {
	BASE_PATH      string `json:"base_path"`
	USER_WORK_PATH string `json:"user_work_path"`
	USER_TMP_PATH  string `json:"user_tmp_path"`
}

type ResourceArgs struct {
	ResourceType string `json:"resource_type"`
	VRAM         string `json:"vram"`
}

type PortSpec struct {
	RandomFlag    string `json:"random_flag"`
	SvcName       string `json:"name"`
	Protocol      string `json:"protocol"`
	NodePort      int    `json:"node_port"`
	ContainerPort int    `json:"container_port"`
}

type ServiceArgs struct {
	AccessPort string     `json:"access_port"`
	Ports      []PortSpec `json:"ports"`
}

type EnvArgs struct {
	Runtime  RuntimeArgs  `json:"runtime"`
	WorkPath WorkPathArgs `json:"workpath"`
	Resource ResourceArgs `json:"resources"`
	Service  ServiceArgs  `json:"service"`
}
