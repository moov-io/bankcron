PLATFORM=$(shell uname -s | tr '[:upper:]' '[:lower:]')
VERSION := $(shell git describe --tags --exact-match 2>/dev/null || git describe --tags --always --dirty 2>/dev/null || echo devel)

.PHONY: build docker release

build:
	go fmt ./...
	@mkdir -p ./bin/
	go build -ldflags "-X main.Version=$(VERSION)" -o ./bin/bankcron github.com/moov-io/bankcron

clean:
	@rm -rf ./bin/ ./tmp/ coverage.txt misspell* staticcheck lint-project.sh

.PHONY: check
check:
ifeq ($(OS),Windows_NT)
	@echo "Skipping checks on Windows, currently unsupported."
else
	@wget -O lint-project.sh https://raw.githubusercontent.com/moov-io/infra/master/go/lint-project.sh
	@chmod +x ./lint-project.sh
	COVER_THRESHOLD=50.0 time ./lint-project.sh
endif

docker: clean docker-hub docker-openshift

docker-hub:
	docker build --pull --build-arg VERSION=$(VERSION) -t moov/bankcron:$(VERSION) -f Dockerfile .
	docker tag moov/bankcron:$(VERSION) moov/bankcron:latest

docker-openshift:
	docker build --pull --build-arg VERSION=$(VERSION) -t quay.io/moov/bankcron:$(VERSION) -f Dockerfile-openshift .
	docker tag quay.io/moov/bankcron:$(VERSION) quay.io/moov/bankcron:latest

release-push:
	docker push moov/bankcron:$(VERSION)
	docker push moov/bankcron:latest

quay-push:
	docker push quay.io/moov/bankcron:$(VERSION)
	docker push quay.io/moov/bankcron:latest
