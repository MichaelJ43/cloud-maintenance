.PHONY: all tidy build package test lint fmt

BIN_DIR := bin
DIST_DIR := dist
GOOS ?= linux
GOARCH ?= arm64

all: tidy build

tidy:
	go mod tidy

build: $(BIN_DIR)/bootstrap-enforcer $(BIN_DIR)/bootstrap-config

$(BIN_DIR)/bootstrap-enforcer: cmd/enforcer/main.go $(wildcard internal/**/*.go pkg/**/*.go)
	mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) go build -trimpath -ldflags="-s -w" -tags lambda.norpc -o $@ ./cmd/enforcer

$(BIN_DIR)/bootstrap-config: cmd/config/main.go $(wildcard internal/**/*.go pkg/**/*.go)
	mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) go build -trimpath -ldflags="-s -w" -tags lambda.norpc -o $@ ./cmd/config

package: build
	mkdir -p $(DIST_DIR)
	cp $(BIN_DIR)/bootstrap-enforcer $(BIN_DIR)/bootstrap && (cd $(BIN_DIR) && zip -q ../$(DIST_DIR)/enforcer.zip bootstrap) && rm -f $(BIN_DIR)/bootstrap
	cp $(BIN_DIR)/bootstrap-config $(BIN_DIR)/bootstrap && (cd $(BIN_DIR) && zip -q ../$(DIST_DIR)/config.zip bootstrap) && rm -f $(BIN_DIR)/bootstrap

test:
	go test ./...

fmt:
	go fmt ./...

lint:
	go vet ./...
