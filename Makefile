GOOS := $(shell go env GOOS)
GOARCH := $(shell go env GOARCH)

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
BUILD_TIME := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -X alert_monitor/internal/appinfo.Name=alert_monitor \
	-X alert_monitor/internal/appinfo.Version=$(VERSION) \
	-X alert_monitor/internal/appinfo.BuildTime=$(BUILD_TIME)

.PHONY: all tidy test lint build build-all run clean

all: tidy test build

tidy:
	go mod tidy

test:
	go test ./...

lint:
	go run github.com/golangci/golangci-lint/cmd/golangci-lint@v1.55.2 run

build:
	@mkdir -p bin
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o bin/alert_monitor ./cmd/alert_monitor

build-all:
	@for pair in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64; do \
		os=$${pair%/*}; arch=$${pair#*/}; \
		GOOS=$$os GOARCH=$$arch CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o "bin/alert_monitor-$$os-$$arch" ./cmd/alert_monitor || exit 1; \
	done

run: build
	./bin/alert_monitor $(ARGS)

clean:
	rm -rf bin
