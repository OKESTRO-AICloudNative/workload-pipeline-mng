helm install prometheus prometheus-community/kube-prometheus-stack --create-namespace --namespace prometheus --set grafana.adminPassword=CHANGE_ME -f kube-prometheus-stack.values
