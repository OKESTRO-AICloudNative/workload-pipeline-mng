#! /bin/bash

CMD_RM=`ls`
BASE_DIR="/data/workload-pipeline-mng"
PROJECT_NAME="test"

# rm -rf $BASE_DIR/$PROJECT_NAME

mkdir -p $BASE_DIR/$PROJECT_NAME/submit
mkdir -p $BASE_DIR/$PROJECT_NAME/logs/submit
mkdir -p $BASE_DIR/$PROJECT_NAME/logs/makeImage
mkdir -p $BASE_DIR/$PROJECT_NAME/logs/validate
mkdir -p $BASE_DIR/$PROJECT_NAME/logs/execution

# chmod 777 -R $BASE_DIR/$PROJECT_NAME

echo "== DONE =="

# for var in {1..10}
# do
#     echo "Processing Node #"$var ...
#     if [ $var -eq 1 ]; then
#         rm -rf $BASE_DIR/$PROJECT_NAME/*

#         mkdir -p $BASE_DIR/$PROJECT_NAME/submit
#         mkdir -p $BASE_DIR/$PROJECT_NAME/logs/submit
#         mkdir -p $BASE_DIR/$PROJECT_NAME/logs/makeImage
#         mkdir -p $BASE_DIR/$PROJECT_NAME/logs/validate
#         mkdir -p $BASE_DIR/$PROJECT_NAME/logs/execution

#         chmod 777 -R $BASE_DIR/$PROJECT_NAME

#     else
#         rm -rf $NFS_DIR/n$var/$PROJECT_NAME/*

#         mkdir -p $NFS_DIR/n$var/$PROJECT_NAME/submit
#         mkdir -p $NFS_DIR/n$var/$PROJECT_NAME/logs/submit
#         mkdir -p $NFS_DIR/n$var/$PROJECT_NAME/logs/makeImage
#         mkdir -p $NFS_DIR/n$var/$PROJECT_NAME/logs/validate
#         mkdir -p $NFS_DIR/n$var/$PROJECT_NAME/logs/execution

#         chmod 777 -R $NFS_DIR/n$var/$PROJECT_NAME
#     fi
# done