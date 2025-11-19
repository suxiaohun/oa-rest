NAMESPACE=biz
MODULE=oa-rest
IMAGE_REPO=47.92.71.9:5000
VERSION=v1.0
BUILD := `git rev-parse --short HEAD`
TAG := ${VERSION}-${BUILD}


init:
	@go mod tidy
	@rm -rf .env
	@cp -a .env.dev .env

gen-meeting:
	@buf generate --path models/meeting
	@protoc-go-inject-tag -input=./models/meeting/*.pb.go
	@mv *.pb.go ./models/meeting

gen-message:
	@buf generate --path models/message
	@protoc-go-inject-tag -input=./models/message/*.pb.go
	@mv *.pb.go ./models/message
gen-task:
	@buf generate --path models/task
	@protoc-go-inject-tag -input=./models/task/*.pb.go
	@mv *.pb.go ./models/task
gen-lnk:
	@buf generate --path models/lnk
	@protoc-go-inject-tag -input=./models/lnk/*.pb.go
	@mv *.pb.go ./models/lnk
gen-setting:
	@buf generate --path models/setting
	@protoc-go-inject-tag -input=./models/setting/*.pb.go
	@mv *.pb.go ./models/setting
gen-sharefile:
	@buf generate --path models/sharefile
	@protoc-go-inject-tag -input=./models/sharefile/*.pb.go
	@mv *.pb.go ./models/sharefile
gen-user:
	@buf generate --path models/user
	@protoc-go-inject-tag -input=./models/user/*.pb.go
	@mv *.pb.go ./models/user

gen-all: gen-message gen-task  gen-meeting gen-lnk gen-sharefile gen-setting gen-user



db-document:
	@go run models/document/syncdb/main.go
db-task:
	@go run models/task/syncdb/main.go

db-user:
	@go run models/user/syncdb/main.go
db-setting:
	@go run models/setting/syncdb/main.go

db-meeting:
	@go run models/meeting/syncdb/main.go

db-message:
	@go run models/message/syncdb/main.go
db-lnk:
	@go run models/lnk/syncdb/main.go

db-sharefile:
	@go run models/sharefile/syncdb/main.go

db-minio:
	@go run models/minio/syncdb/main.go



db-all: db-user db-task db-meeting db-message db-lnk db-sharefile db-minio db-setting


run:
	@go run -mod=readonly ./cmd/oa-rest

build:
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o ./bin/${MODULE} ./cmd/oa-rest

image: build
	@docker build -t ${IMAGE_REPO}/${NAMESPACE}/${MODULE}:${TAG} .
	@echo ${IMAGE_REPO}/${NAMESPACE}/${MODULE}:${TAG}

push: image
	@docker push ${IMAGE_REPO}/${NAMESPACE}/${MODULE}:${TAG}
	@echo
	@echo ${IMAGE_REPO}/${NAMESPACE}/${MODULE}:${TAG}


image2: build
	@rm -rf ${MODULE}-*.tar
	@docker build -t ${MODULE}:${TAG} .
	@echo ${MODULE}:${TAG}


scp: image2
	@docker save -o ${MODULE}-${TAG}.tar ${MODULE}:${TAG}
	@scp -P23888 ${MODULE}-${TAG}.tar root@60.208.118.42:/home/devops/images
	@ssh -p23888 root@60.208.118.42 "docker load -i /home/devops/images/${MODULE}-${TAG}.tar"
	@ssh -p23888 root@60.208.118.42 "sed -i \"s|image: ${MODULE}:${VERSION}-.*|image: ${MODULE}:${TAG}|g\" /home/devops/docker-compose.yaml"
	@ssh -p23888 root@60.208.118.42 "docker compose -f /home/devops/docker-compose.yaml up -d ${MODULE} --no-deps"

scp2: image2
	@docker save -o ${MODULE}-${TAG}.tar ${MODULE}:${TAG}
	@scp ${MODULE}-${TAG}.tar root@192.168.0.201:/home/devops/images
	@ssh root@192.168.0.201 "docker load -i /home/devops/images/${MODULE}-${TAG}.tar"
	@ssh root@192.168.0.201 "sed -i \"s|image: ${MODULE}:${VERSION}-.*|image: ${MODULE}:${TAG}|g\" /home/devops/docker-compose.yaml"
	@ssh root@192.168.0.201 "docker compose -f /home/devops/docker-compose.yaml up -d ${MODULE} --no-deps"


scp51: image2
	@docker save -o ${MODULE}-${TAG}.tar ${MODULE}:${TAG}
	@scp ${MODULE}-${TAG}.tar root@192.168.1.51:/home/devops/images
	@ssh root@192.168.1.51 "docker load -i /home/devops/images/${MODULE}-${TAG}.tar"
	@ssh root@192.168.1.51 "sed -i \"s|image: ${MODULE}:${VERSION}-.*|image: ${MODULE}:${TAG}|g\" /home/devops/docker-compose.yaml"
	@ssh root@192.168.1.51 "docker compose -f /home/devops/docker-compose.yaml up -d ${MODULE} --no-deps"

deploy:
	@ssh -p23888 root@60.208.118.42 "sed -i \"s|image: ${MODULE}:${VERSION}-.*|image: ${MODULE}:${TAG}|g\" /home/devops/docker-compose.yaml"
	@ssh -p23888 root@60.208.118.42 "docker compose -f /home/devops/docker-compose.yaml up -d ${MODULE} --no-deps"


LATEST_COMMIT :=$(shell git ls-remote https://gitee.com/darkeva/ai-nova master | cut -f1)
version:
	@echo "latest commit: $(LATEST_COMMIT)"
	@go get gitee.com/darkeva/ai-nova@$(LATEST_COMMIT)
	@echo "done"

.PHONY: init image build
db-all: db-message db-task db-sharefile
