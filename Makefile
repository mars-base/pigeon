VERSION    ?= 0.1.0
PREFIX     ?= /usr/local
LOCAL_BIN  ?= $(HOME)/.local/bin
LOG        ?= /tmp/pigeon-serve.log

# Append -dirty when tracked files carry uncommitted changes.
DIRTY         := $(shell git status --porcelain --untracked-files=no 2>/dev/null | head -n 1)
BUILD_VERSION := $(VERSION)$(if $(DIRTY),-dirty)
LDFLAGS       := -s -w -X github.com/mars-base/pigeon/internal/version.Version=$(BUILD_VERSION)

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

.PHONY: build install run dev restart test vet tidy fmt docs docs-build

build:
	go build -trimpath -ldflags '$(LDFLAGS)' -o pigeon ./cmd/pigeon

install: build
	$(INSTALL_SUDO) mkdir -p $(INSTALL_BIN)
	$(INSTALL_SUDO) install -m 0755 pigeon $(INSTALL_BIN)/pigeon
	-@if [ "$(INSTALL_BIN)" = "$(LOCAL_BIN)" ]; then sudo -n rm -f $(PREFIX)/bin/pigeon; else rm -f $(LOCAL_BIN)/pigeon; fi
	@echo "installed $(BUILD_VERSION) -> $(INSTALL_BIN)/pigeon"

run: build
	./pigeon serve

dev: build
	./pigeon serve --web web

# Rebuild and restart the running server in dev mode (web/ served from disk).
restart: build
	-pkill -x pigeon
	@sleep 0.5
	@nohup ./pigeon serve --web web >> $(LOG) 2>&1 & echo "pigeon restarted in dev mode (log: $(LOG))"
	@sleep 1
	@curl -fsS http://127.0.0.1:8787/api/health && echo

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