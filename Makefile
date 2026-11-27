GOOS ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)

VERSION ?= $(shell git describe --tags --abbrev=0 2>/dev/null || echo "0.0.1")
GIT_SHA := $(shell git rev-parse --short HEAD)
BUILD_TIME := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

CGO_ENABLED := 0
LDFLAGS = -X main.version=$(VERSION) \
          -X main.gitSHA=$(GIT_SHA) \
          -X main.buildTime=$(BUILD_TIME)

.PHONY: all build clean tidy test info

all: build

build:
	mkdir -p bin
	CGO_ENABLED=$(CGO_ENABLED) GOOS=$(GOOS) GOARCH=$(GOARCH) \
		go build -ldflags "$(LDFLAGS)" \
		-o bin/grype-remediator-$(GOOS)-$(GOARCH) .

run_example:
	go run -ldflags "$(LDFLAGS)" ./main.go -go.mod tests/go.mod -grype.tsv tests/grype.tsv

tidy:
	go mod tidy

test:
	go test -race -coverpkg=./... -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tail -n 1

# Display build configuration
info:
	@echo "Version:    $(VERSION)"
	@echo "Git SHA:    $(GIT_SHA)"
	@echo "Build time: $(BUILD_TIME)"
	@echo "GOOS:       $(GOOS)"
	@echo "GOARCH:     $(GOARCH)"
	@echo "CGO:        $(CGO_ENABLED)"

clean:
	rm -rf bin
	go clean -testcache
