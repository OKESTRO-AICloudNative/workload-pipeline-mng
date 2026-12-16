#!/bin/sh

echo "Enter Project name: "
read PROJECT_NAME
echo "Enter ID: "
read ID
echo "Enter t_no:"
read TNO

sleep 1

kubectl delete pod --grace-period=0 --force --namespace $PROJECT_NAME i-$ID-$TNO
sleep 2

kubectl delete pvc -n $PROJECT_NAME i-$ID-$TNO-pv-pvc
sleep 1
kubectl delete pv -n $PROJECT_NAME i-$ID-$TNO-pv

echo "== Done =="