image_name=testuser

tag=v1.0

dev-env:
	set-git
build:
	build-docker

#### docker #####
build-docker:
	docker build -f ./Dockerfile -t $(image_name):$(tag) .

run-docker:
	docker run -it -d --shm-size=8G --init --name $(image_name) $(image_name):$(tag)
#	docker run -it -d --shm-size=8G --init --name $(image_name) $(image_name):$(tag) sleep infinity

exec-docker:
	docker exec -it $(image_name) /bin/bash

rm-docker:
	docker stop $(image_name) && docker rm $(image_name)
#################

clean:
	docker rmi -f $$(docker images -f "dangling=true" -q)

clean-all:
	docker rmi -f $$(docker images -q) 