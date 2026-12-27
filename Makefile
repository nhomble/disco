.PHONY: all build test fmt clean install registry

all: build

build:
	go build -ldflags="-w -s" -o disco ./cmd/disco

test:
	go vet ./...
	go test ./...

fmt:
	go fmt ./...

clean:
	rm -rf disco registry

install:
	go install -ldflags="-w -s" ./cmd/...

registry:
	./scripts/registry.sh
