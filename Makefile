SOURCE=$(shell find . -name '*.go' | grep -v vendor/)
SOURCE_DIRS = cmd pkg itests

VERSION=$(shell git describe --tags --always --dirty)

.PHONY: vendor vetcheck fmtcheck clean build test

all: vendor vetcheck fmtcheck test mod-clean build-native

ver:
	@echo Building version: $(VERSION)

test:
	go test -cover $$(go list ./...)

test-race-coverage:
	go test -timeout 20m -race -coverprofile=coverage.txt -covermode=atomic $$(go list ./...)

fmtcheck:
	@gofmt -l -s $(SOURCE_DIRS) | grep ".*\.go"; if [ "$$?" = "0" ]; then exit 1; fi

mod-clean:
	go mod tidy

clean:
	@rm -rf build
	go mod tidy

vendor:
	go mod vendor

vetcheck:
	go vet ./...
	golangci-lint run -c .golangci.yml

build-native:
	@go build -o build/bin/native/waves-invoker -ldflags="-X main.version=$(VERSION)" invoker.go
build-linux-amd64:
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o build/bin/linux-amd64/waves-invoker -ldflags="-X main.version=$(VERSION)" invoker.go
build-linux-arm64:
	@CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o build/bin/linux-arm64/waves-invoker -ldflags="-X main.version=$(VERSION)" invoker.go
build-darwin-amd64:
	@CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -o build/bin/darwin-amd64/waves-invoker -ldflags="-X main.version=$(VERSION)" invoker.go
build-darwin-arm64:
	@CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -o build/bin/darwin-arm64/waves-invoker -ldflags="-X main.version=$(VERSION)" invoker.go
build-windows-amd64:
	@CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o build/bin/windows-amd64/waves-invoker.exe -ldflags="-X main.version=$(VERSION)" invoker.go

release: ver build-linux-amd64 build-linux-arm64 build-darwin-amd64 build-darwin-arm64 build-windows-amd64

dist: release
	@mkdir -p build/dist
	@cd ./build/; zip -j ./dist/waves-invoker_$(VERSION)_Windows-amd64.zip ./bin/windows-amd64/waves-invoker*
	@cd ./build/bin/linux-amd64/; tar pzcvf ../../dist/waves-invoker_$(VERSION)_Linux-amd64.tar.gz ./waves-invoker*
	@cd ./build/bin/darwin-amd64/; tar pzcvf ../../dist/waves-invoker_$(VERSION)_macOS-amd64.tar.gz ./waves-invoker*
	@cd ./build/bin/darwin-arm64/; tar pzcvf ../../dist/waves-invoker_$(VERSION)_macOS-arm64.tar.gz ./waves-invoker*

