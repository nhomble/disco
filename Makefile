.PHONY: all build test fmt clean install

all: build

build:
	go build -ldflags="-w -s" -o disco ./cmd/disco

test:
	go vet ./...
	go test ./...

fmt:
	go fmt ./...

clean:
	rm -f disco

install:
	go install -ldflags="-w -s" ./cmd/...
