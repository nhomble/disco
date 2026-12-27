PLATFORMS = darwin/arm64 darwin/amd64 linux/arm64 linux/amd64 windows/amd64

.PHONY: all build dist test fmt clean install

all: build

build:
	go build -ldflags="-w -s" -o disco ./cmd/disco

dist:
	for p in $(PLATFORMS); do \
		GOOS=$${p%/*} GOARCH=$${p#*/} CGO_ENABLED=0 \
		go build -trimpath -ldflags="-w -s" -o dist/disco-$${p%/*}-$${p#*/} ./cmd/disco || exit 1; \
	done

test:
	go vet ./...
	go test ./...

fmt:
	go fmt ./...

clean:
	rm -f disco

install:
	go install -ldflags="-w -s" ./cmd/...
