package k8s

import (
	"context"
	"encoding/json"

	f "workload-pipeline-mng/components/core/common/function"

	//////////////////////////////////////
	// in master mode
	// "k8s.io/client-go/tools/clientcmd"
	// "k8s.io/client-go/util/homedir"
	//////////////////////////////////////

	jsoniter "github.com/json-iterator/go"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

var ClientSetInstance *kubernetes.Clientset = nil

func GetPodName(argId, argTno string) string {

	var retPodName string

	logPrefix := POD_NAME_PREFIX

	retPodName = logPrefix + f.ReNamedID(argId) + "-" + argTno

	return retPodName
}

func GetClientSet_Instance() *kubernetes.Clientset {

	if ClientSetInstance == nil {
		////////////////////////////////////////////////////////////////
		// in master node
		// var kubeconfig *string
		// if home := homedir.HomeDir(); home != "" {
		// 	kubeconfig = flag.String("kubeconfig", filepath.Join(home, ".kube", "config"), "(optional) absolute path to the kubeconfig file")
		// } else {
		// 	kubeconfig = flag.String("kubeconfig", "", "absolute path to the kubeconfig file")
		// }
		// flag.Parse()

		// // use the current context in kubeconfig
		// config, _ := clientcmd.BuildConfigFromFlags("", *kubeconfig)
		////////////////////////////////////////////////////////////////

		////////////////////////////////////////////////////////////////
		// in cluster mode
		// creates the in-cluster config
		config, err := rest.InClusterConfig()
		f.Check(err)
		////////////////////////////////////////////////////////////////

		// creates the clientset
		ClientSetInstance, _ := kubernetes.NewForConfig(config)

		return ClientSetInstance
	}
	return ClientSetInstance
}

func GetPodsList(argNamespace string) *v1.PodList {

	clientSet := GetClientSet_Instance()

	// get pods (list) from namespace
	pods, err := clientSet.CoreV1().Pods(argNamespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err.Error())
	}
	// log.Printf("There are %d pods in the cluster\n", len(pods.Items))

	return pods
}

func IsExistdPod(argPod, argNameSpace string) bool {

	ret := false

	pods := GetPodsList(argNameSpace)

	for _, pod := range pods.Items {
		byteData, _ := json.Marshal(pod)

		// {podName}: 'i-{teamName}-t_no
		podName := jsoniter.Get(byteData, "metadata", "name").ToString()

		if argPod == podName {
			podStatus := jsoniter.Get(byteData, "status", "phase").ToString()

			if podStatus == "Running" {
				ret = true
			} else {
				continue
			}
		} else {
			continue
		}
	}

	return ret
}

func GetPvName(argPodName string) string {
	return argPodName + "-pv"
}

func GetPvcName(argPodName string) string {
	return argPodName + "-pv-pvc"
}

func GetSVCName(argId, argTno string) string {

	var retPodName string

	logPrefix := SVC_NAME_PREFIX

	retPodName = logPrefix + f.ReNamedID(argId) + "-" + argTno

	return retPodName
}
