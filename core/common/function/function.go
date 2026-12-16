package function

import (
	"strings"
)

func Check(e error) {
	if e != nil {
		panic(e.Error())
		// log.Fatalf("[ERROR] msg: %v\n", e)
	}
}

// Kubernetes에 Pod, Pv, Pvc 등을 위해 TeamId의 소문자 변경 및 특수문자 제거
func ReNamedID(teamId string) string {
	var retStr string

	retStr = strings.ToLower(teamId)

	retStr = strings.Replace(retStr, ".", "", -1)
	retStr = strings.Replace(retStr, "-", "", -1)
	retStr = strings.Replace(retStr, "_", "", -1)

	return retStr
}
