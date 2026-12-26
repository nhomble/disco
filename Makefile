.PHONY: all build test fmt clean install

all: build

build:
	go build -ldflags="-w -s" -o visualizer ./cmd/visualizer

test:
	go vet ./...
	go test ./...

fmt:
	go fmt ./...

clean:
	rm -f visualizer

install:
	go install -ldflags="-w -s" ./cmd/... ./examples/...
