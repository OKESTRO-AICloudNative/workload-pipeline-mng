image_name=telegram_bot_commander
yaml_name=telegramBotCommander

tag= v0.1.0
repository_url=registry.example.com:5000
project_name=dev-ketiops-msa

dev-env: set-git
build: build-docker

#### dev-env ####
set-git:
	git config --local commit.template .gitmessage.txt


#### docker #####
build-docker:

# change directory to source path & build project
	@echo "Building Go program... *" $(image_name):$(tag)
	cd src && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -ldflags="-s -w" -o main
# cd src && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -mod vendor -a -ldflags="-s -w" -o main

# build docker image
	@echo "Made docker image..."
	docker build -f docker/Dockerfile -t $(image_name):$(tag) .

# remove birany file
	@echo "Remove binary file..."
	rm -rf ./src/main

	@echo "[INFO] Complete build image..."

run-docker:
	docker run -it -d --shm-size=8G --init --name $(image_name) $(image_name):$(tag)

exec-docker:
	docker exec -it $(image_name) /bin/bash

rm-docker:
	docker stop $(image_name) && docker rm $(image_name)
#################


#### image management ####
push-image:
	docker tag $(image_name):$(tag) $(repository_url)/$(project_name)/$(image_name):$(tag)
	docker push $(repository_url)/$(project_name)/$(image_name):$(tag)

clean:
	docker rmi -f $$(docker images -f "dangling=true" -q)

#### k8s ####
apply-k8s:
	kubectl apply -f ../../k8s-yaml/components/$(yaml_name).yaml

delete-k8s:
	kubectl delete -f ../../k8s-yaml/components/$(yaml_name).yaml
