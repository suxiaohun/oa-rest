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

gen-cc:
	@buf generate --path models/cc
	@protoc-go-inject-tag -input=./models/cc/*.pb.go
	@mv *.pb.go ./models/cc

gen-customer:
	@buf generate --path models/customer
	@protoc-go-inject-tag -input=./models/customer/*.pb.go
	@mv *.pb.go ./models/customer

gen-ticket:
	@buf generate --path models/ticket
	@protoc-go-inject-tag -input=./models/ticket/*.pb.go
	@mv *.pb.go ./models/ticket

gen-template:
	@buf generate --path models/template
	@protoc-go-inject-tag -input=./models/template/*.pb.go
	@mv *.pb.go ./models/template

gen-local:
	@buf generate --path models/local
	@protoc-go-inject-tag -input=./models/local/*.pb.go
	@mv *.pb.go ./models/local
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

gen-all: gen-cc gen-customer gen-ticket gen-template gen-message



db-cc:
	@go run models/cc/syncdb/main.go
db-customer:
	@go run models/customer/syncdb/main.go
db-user:
	@go run models/user/syncdb/main.go
db-ticket:
	@go run models/ticket/syncdb/main.go
db-template:
	@go run models/template/syncdb/main.go
db-message:
	@go run models/message/syncdb/main.go

db-all: db-cc db-customer db-ticket db-template db-message

run:
	@go run .

build:
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o ${MODULE}

image: build
	@docker build -t ${IMAGE_REPO}/${NAMESPACE}/${MODULE}:${TAG} .
	@echo ${IMAGE_REPO}/${NAMESPACE}/${MODULE}:${TAG}

push: image
	@docker push ${IMAGE_REPO}/${NAMESPACE}/${MODULE}:${TAG}
	@echo
	@echo ${IMAGE_REPO}/${NAMESPACE}/${MODULE}:${TAG}


.PHONY: init image build