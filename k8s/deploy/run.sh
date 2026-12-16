#!/bin/bash

# 사용자 입력
read -p "*** Enter '[a] Apply' or '[d] Delete' or '[r] Re-Apply': " command
read -p "*** Enter item. 
'[c] Comminicator', '[im] ImageMaker', '[ip] ImagePusher', '[d] DeployManager'
'[s] ServiceManager', '[w] WorkspaceChecker' '[t] telegramBotCommander': " item

# Set Command
if [ "$command" == "a" ]; then
    comm="apply"
elif [ "$command" == "d" ]; then
    comm="delete"
elif [ "$command" == "r" ]; then
    comm="-"
else
    echo "Invalid command."
fi

if [ "$item" == "c" ]; then
    file="communicator.yaml"
elif [ "$item" == "im" ]; then
    file="image-maker.yaml"
elif [ "$item" == "ip" ]; then
    file="image-pusher.yaml"
elif [ "$item" == "d" ]; then
    file="deploy-manager.yaml"
elif [ "$item" == "s" ]; then
    file="service-manager.yaml"
elif [ "$item" == "w" ]; then
    file="workspace-checker.yaml"
elif [ "$item" == "t" ]; then
    file="telegramBotCommander.yaml"
else
    echo "Invalid item(file)."
fi

# Run Command
if [ "$command" == "r" ]; then
    kubectl delete -f $file
    sleep 1
    kubectl apply -f $file
else
    kubectl $comm -f $file
fi



