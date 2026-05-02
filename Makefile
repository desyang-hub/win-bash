APP       := winbash
MODULE    := github.com/win-bash
VERSION   := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS   := -s -w -X $(MODULE)/cmd/winbash.version=$(VERSION)

.PHONY: all build build-race build-windows test test-coverage clean fmt lint tidy release setup help

all: build

build:
	go build -ldflags "$(LDFLAGS)" -o $(APP).exe ./cmd/winbash

build-race:
	CGO_ENABLED=1 go build -race -ldflags "$(LDFLAGS)" -o $(APP)_race.exe ./cmd/winbash

build-windows:
	GOOS=windows GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o dist/$(APP)-windows-amd64.exe ./cmd/winbash
	GOOS=windows GOARCH=386  go build -ldflags "$(LDFLAGS)" -o dist/$(APP)-windows-386.exe  ./cmd/winbash
	GOOS=windows GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o dist/$(APP)-windows-arm64.exe ./cmd/winbash

test:
	go test -v -race -count=1 ./internal/... ./pkg/...

test-coverage:
	go test -v -race -coverprofile=coverage.out -covermode=atomic ./internal/... ./pkg/...
	go tool cover -html=coverage.out -o coverage.html

clean:
	rm -rf dist/
	rm -f $(APP).exe $(APP)_race.exe
	go clean -cache

fmt:
	gofmt -s -w ./
	goimports -w ./

lint:
	golangci-lint run ./...

tidy:
	go mod tidy

setup:
	go mod download

help:
	@grep -E '^[a-zA-Z_-]+:' Makefile | sort | head -n -1 | while read -r line; do \
		target=$$(echo "$$line" | cut -d: -f1); \
		desc=$$(grep "$$line" Makefile | head -1 | sed 's/.*## //'); \
		printf "  \033[36m%-20s\033[0m %s\n" "$$target" "$$desc"; \
	done
