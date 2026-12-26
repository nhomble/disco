.PHONY: all build test fmt clean install registry

all: build

build:
	go build -ldflags="-w -s" -o visualizer ./cmd/visualizer

test:
	go vet ./...
	go test ./...

fmt:
	go fmt ./...

clean:
	rm -rf visualizer registry

install:
	go install -ldflags="-w -s" ./cmd/...

registry:
	./scripts/registry.sh
