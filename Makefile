IMG ?= ghcr.io/agenium/k8s-operator:latest

.PHONY: all build test docker-build docker-push install uninstall deploy undeploy manifests generate fmt vet

all: build

build:
	go build -o bin/manager main.go

test:
	go test ./... -v

docker-build:
	docker build -t ${IMG} .

docker-push:
	docker push ${IMG}

install: manifests
	kubectl apply -f config/crd/bases/

uninstall:
	kubectl delete -f config/crd/bases/

deploy: install
	kubectl apply -f config/rbac/
	kubectl apply -f config/manager/

undeploy:
	kubectl delete -f config/manager/
	kubectl delete -f config/rbac/

manifests:
	@echo "CRD manifests are in config/crd/bases/"

generate:
	controller-gen object:headerFile="hack/boilerplate.go.txt" paths="./..."

fmt:
	go fmt ./...

vet:
	go vet ./...

helm-install:
	helm install agenium-operator charts/agenium-operator/

helm-uninstall:
	helm uninstall agenium-operator
