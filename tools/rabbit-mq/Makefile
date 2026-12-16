
tag=v1.0.0

image_name=rabbitmq
container_name = rabbitmq

repository_url = registry.example.com:5000
project_name=workload-pipeline-mng


#### docker #####
build-docker:
	docker build -f docker/Dockerfile -t $(image_name):$(tag) .

run-docker:
	docker run -i -t -d -p 32000:32000 --shm-size=8G --init --name $(container_name) $(image_name):$(tag) 

exec-docker:
	docker exec -it $(container_name) /bin/bash

rm-docker:
	docker stop $(container_name) && docker rm $(container_name)
#################


#### image management ####
push-image:
	docker tag $(image_name):$(tag) $(repository_url)/$(project_name)/$(image_name):$(tag)
	docker push $(repository_url)/$(project_name)/$(image_name):$(tag)
