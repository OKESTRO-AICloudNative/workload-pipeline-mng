package main

import (
	f "workload-pipeline-mng/components/core/common/function"
	k8s "workload-pipeline-mng/components/core/common/utils-api/k8s"
	lib "workload-pipeline-mng/components/core/workspaceChecker/src/lib"

	"encoding/json"
	"log"
	"os"
	"sync"
)

const (
	SERVER_INFO_FILE = "./input/inferenceServer.json"
)

func init() {
	os.Setenv("TZ", "Asia/Seoul")
}

var serverInfo []lib.ServerInfo
var wg sync.WaitGroup

func init() {
	wg.Add(3)

	readFile, err := os.ReadFile(SERVER_INFO_FILE)
	f.Check(err)

	json.Unmarshal(readFile, &serverInfo)
}

func main() {

	log.Println("Workspace Checker")

	go lib.RemoteDockerPrune(serverInfo, lib.PRUNE_INTERVAL)
	go lib.ProcessingByPodStatus(serverInfo, k8s.NAMESPACE, lib.POD_CHECK_INTERVAL)
	go lib.ReconcileNodePortTable(k8s.NAMESPACE, lib.RECONCILE_INTERVAL, lib.RESERVED_TTL, lib.ORPHAN_TTL)

	wg.Wait()
}
