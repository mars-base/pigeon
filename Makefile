VERSION    ?= 0.1.0
PREFIX     ?= /usr/local
LOCAL_BIN  ?= $(HOME)/.local/bin
INSTALL_BIN ?= $(shell [ -w $(PREFIX)/bin ] && echo $(PREFIX)/bin || echo $(LOCAL_BIN))
LDFLAGS    := -s -w -X github.com/mars-base/pigeon/internal/version.Version=$(VERSION)

.PHONY: build install run test vet tidy fmt docs docs-build

build:
	go build -trimpath -ldflags '$(LDFLAGS)' -o pigeon ./cmd/pigeon

install: build
	mkdir -p $(INSTALL_BIN)
	install -m 0755 pigeon $(INSTALL_BIN)/pigeon
	@echo "installed $(VERSION) -> $(INSTALL_BIN)/pigeon"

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