package function

import (
	config "workload-pipeline-mng/components/core/common/config"
	status "workload-pipeline-mng/components/core/common/status"
)

// get log path that existed log file
func MakeLogPath(argId, argProject, argStatus string) string {

	var retPath string
	var subPath string

	switch argStatus {
	case status.SUBMIT_ERROR:
		subPath = "submit"
	case status.VALIDATE_ERROR:
		subPath = "validate"
	case status.MAKE_IMAGE_ERROR:
		subPath = "makeImage"
	case status.EXECUTION_ERROR, status.EXECUTION_GPU_LIMIT_OUT, status.EXECUTION_TIMEOUT:
		subPath = "execution"
	default:
	}

	retPath = config.BASE_DIR + argProject + "/logs/" + subPath + "/" + argId

	return retPath
}
