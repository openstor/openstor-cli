export GOTOOLCHAIN := local

PWD := $(shell pwd)
GOPATH := $(shell go env GOPATH)
LDFLAGS := $(shell go run buildscripts/gen-ldflags.go)

GOARCH := $(shell go env GOARCH)
GOOS := $(shell go env GOOS)

BUILD_LDFLAGS := '$(LDFLAGS)'

VERSION ?= $(shell git describe --tags)
TAG ?= "ghcr.io/openstor/openstor-cli:$(VERSION)"

all: build

checks:
	@echo "Checking dependencies"
	@(env bash $(PWD)/buildscripts/checkdeps.sh)

getdeps:
	@mkdir -p ${GOPATH}/bin
	@${GOPATH}/bin/golangci-lint version 2>/dev/null | grep -q 'version 2.15.0 ' || (echo "Installing golangci-lint v2.15.0" && go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0)
	@which stringer 1>/dev/null || (echo "Installing stringer" && go install golang.org/x/tools/cmd/stringer@latest)

crosscompile:
	@(env bash $(PWD)/buildscripts/cross-compile.sh)

verifiers: getdeps vet fmt lint

docker: build
	@docker build -t $(TAG) . -f Dockerfile.dev

vet:
	@echo "Running $@"
	@GO111MODULE=on go vet github.com/openstor/openstor-cli/...

fmt:
	@echo "Running $@"
	@GO111MODULE=on gofmt -d cmd/
	@GO111MODULE=on gofmt -d pkg/
	@GO111MODULE=on gofmt -d internal/ cmd/openstor-console/

lint:
	@echo "Running $@ check"
	@GO111MODULE=on ${GOPATH}/bin/golangci-lint run --timeout=5m --config ./.golangci.yml

# Builds openstor-cli, runs the verifiers then runs the tests.
check: test
test: verifiers build
	@echo "Running unit tests"
	@GO111MODULE=on CGO_ENABLED=0 go test -tags kqueue ./... 1>/dev/null
	@echo "Running functional tests"
	@(env bash $(PWD)/functional-tests.sh)

test-race: verifiers build
	@echo "Running unit tests under -race"
	@GO111MODULE=on go test -race -v --timeout 20m ./...

# Verify openstor-cli binary
verify:
	@echo "Verifying build with race"
	@GO111MODULE=on CGO_ENABLED=1 go build -race -tags kqueue -trimpath --ldflags "$(LDFLAGS)" -o $(PWD)/openstor-cli 1>/dev/null
	@echo "Running functional tests"
	@(env bash $(PWD)/functional-tests.sh)

# Builds openstor-cli locally.
build: checks
	@echo "Building openstor-cli binary to './openstor-cli'"
	@GO111MODULE=on CGO_ENABLED=0 go build -trimpath -tags kqueue --ldflags $(BUILD_LDFLAGS) -o $(PWD)/openstor-cli

# Local console (read-only by default).
build-console:
	@GO111MODULE=on CGO_ENABLED=0 go build -mod=readonly -trimpath -o $(PWD)/openstor-console ./cmd/openstor-console

test-console:
	@GO111MODULE=on go test -mod=readonly ./internal/clienttransport ./internal/storageclient ./internal/console/... ./cmd/openstor-console
	@node buildscripts/test-console-web.js

# Builds openstor-cli and installs it to $GOPATH/bin.
install: build
	@echo "Installing openstor-cli binary to '$(GOPATH)/bin/openstor-cli'"
	@mkdir -p $(GOPATH)/bin && cp -f $(PWD)/openstor-cli $(GOPATH)/bin/openstor-cli
	@echo "Installation successful. To learn more, try \"openstor-cli --help\"."

clean:
	@echo "Cleaning up all the generated files"
	@find . -name '*.test' | xargs rm -fv
	@find . -name '*~' | xargs rm -fv
	@rm -rvf openstor-cli openstor-cli.exe
	@rm -f openstor-console openstor-console.exe
	@rm -rvf build
	@rm -rvf release
