VERSION    ?= 0.1.0
PREFIX     ?= /usr/local
LOCAL_BIN  ?= $(HOME)/.local/bin
LDFLAGS    := -s -w -X github.com/mars-base/pigeon/internal/version.Version=$(VERSION)

ifeq ($(shell [ -w $(PREFIX)/bin ] && echo yes),yes)
INSTALL_BIN  := $(PREFIX)/bin
INSTALL_SUDO :=
else ifeq ($(shell sudo -n true 2>/dev/null && echo yes),yes)
INSTALL_BIN  := $(PREFIX)/bin
INSTALL_SUDO := sudo
else
INSTALL_BIN  := $(LOCAL_BIN)
INSTALL_SUDO :=
endif

.PHONY: build install run dev test vet tidy fmt docs docs-build

build:
	go build -trimpath -ldflags '$(LDFLAGS)' -o pigeon ./cmd/pigeon

install: build
	$(INSTALL_SUDO) mkdir -p $(INSTALL_BIN)
	$(INSTALL_SUDO) install -m 0755 pigeon $(INSTALL_BIN)/pigeon
	-@if [ "$(INSTALL_BIN)" = "$(LOCAL_BIN)" ]; then sudo -n rm -f $(PREFIX)/bin/pigeon; else rm -f $(LOCAL_BIN)/pigeon; fi
	@echo "installed $(VERSION) -> $(INSTALL_BIN)/pigeon"

run: build
	./pigeon serve

dev: build
	./pigeon serve --web web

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