VERSION ?= 0.1.0
LDFLAGS := -s -w -X github.com/mars-base/pigeon/internal/version.Version=$(VERSION)

.PHONY: build install run test vet tidy fmt docs docs-build

build:
	go build -trimpath -ldflags '$(LDFLAGS)' -o pigeon ./cmd/pigeon

install:
	go install -trimpath -ldflags '$(LDFLAGS)' ./cmd/pigeon

run: build
	./pigeon serve

test:
	go test ./...

vet:
	go vet ./...

tidy:
	go mod tidy

fmt:
	gofmt -w cmd internal web

docs:
	cd site && hugo server

docs-build:
	cd site && hugo --gc --minify