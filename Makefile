BINARY := usconv
VERSION ?= dev

GOOS ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)

LDFLAGS := -s -w
BUILD_FLAGS := -trimpath -ldflags "$(LDFLAGS)"

.PHONY: build build-current build-linux build-all install clean test fmt tidy

build: build-current

build-current:
	@mkdir -p bin
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) \
		go build $(BUILD_FLAGS) \
		-o bin/$(BINARY)-$(GOOS)-$(GOARCH) .

build-linux:
	@mkdir -p bin
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
		go build $(BUILD_FLAGS) \
		-o bin/$(BINARY)-linux-amd64 .

build-all: build-current build-linux

install:
	CGO_ENABLED=0 go build $(BUILD_FLAGS) -o $(BINARY) .
	install -m 0755 $(BINARY) /usr/local/bin/$(BINARY)
	rm -f $(BINARY)

test:
	go test ./...

fmt:
	gofmt -w .

tidy:
	go mod tidy

clean:
	rm -rf bin
	rm -f $(BINARY)