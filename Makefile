VERSION    ?= 0.1.0
PREFIX     ?= /usr/local
LOCAL_BIN  ?= $(HOME)/.local/bin
LOG        ?= /tmp/pigeon-serve.log

# Version comes from the nearest tag, so a build after v1.0.0 reports
# v1.0.0-2-g1085798 instead of a stale hard-coded number. Falls back to
# VERSION only when no tag is reachable (a shallow clone, or a tarball with no
# .git). --dirty marks uncommitted changes.
GIT_VERSION := $(shell git describe --tags --dirty 2>/dev/null)
BUILD_VERSION := $(if $(GIT_VERSION),$(GIT_VERSION),$(VERSION)-dirty-$(shell date +%Y%m%d-%H%M))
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

.PHONY: build install run dev restart test vet tidy fmt docs docs-build i18n-build i18n-check i18n-test i18n-translate cross windows macos

build:
	go build -trimpath -ldflags '$(LDFLAGS)' -o pigeon ./cmd/pigeon

# Cross-compiled binaries for the platforms a release ships but this machine
# cannot run. Same flags as the CI release job; artifacts land in dist/, which
# .gitignore already covers.
cross:
	@mkdir -p dist
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags '$(LDFLAGS)' -o dist/pigeon-windows-amd64.exe ./cmd/pigeon
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -trimpath -ldflags '$(LDFLAGS)' -o dist/pigeon-windows-arm64.exe ./cmd/pigeon
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags '$(LDFLAGS)' -o dist/pigeon-darwin-amd64 ./cmd/pigeon
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags '$(LDFLAGS)' -o dist/pigeon-darwin-arm64 ./cmd/pigeon
	@ls -la dist/

windows:
	@mkdir -p dist
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags '$(LDFLAGS)' -o dist/pigeon-windows-amd64.exe ./cmd/pigeon
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -trimpath -ldflags '$(LDFLAGS)' -o dist/pigeon-windows-arm64.exe ./cmd/pigeon
	@ls -la dist/

macos:
	@mkdir -p dist
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags '$(LDFLAGS)' -o dist/pigeon-darwin-amd64 ./cmd/pigeon
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags '$(LDFLAGS)' -o dist/pigeon-darwin-arm64 ./cmd/pigeon
	@ls -la dist/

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

# Regenerate web/app/i18n.js and web/app/i18n/<lang>.js from the JSON sources
# and the Go language registry. Run after editing any of them.
i18n-build:
	node scripts/i18n-build.js

# Validate the translation sources: key parity, placeholders, failed fy runs.
i18n-check:
	node scripts/i18n-check.js

# Exercise the generated t(): plural categories, fallbacks, no bare keys.
i18n-test:
	node scripts/i18n-test.js

# Machine-translate en.json into every other registered language. Requires the
# `fy` binary, and OpenCC for zh-TW (OPENCC_PYTHON overrides its interpreter).
i18n-translate:
	node scripts/i18n-translate.js

docs:
	cd site && hugo server

docs-build:
	cd site && hugo --gc --minify