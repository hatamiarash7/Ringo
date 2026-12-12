GO ?= go
GOFMT ?= gofmt
BUILD_FLAGS ?= -trimpath -buildvcs=false
PREFIX ?= /usr/local
export RINGO_VERSION := $(shell git describe --tags --abbrev=0 2>/dev/null || echo dev)
VERSION_LDFLAGS = -ldflags "-X main.version=$$RINGO_VERSION"

.DEFAULT_GOAL := help

##@ General

.PHONY: help
help: ## Show this help
	@awk 'BEGIN {FS = ":.*##"; printf "Usage: make \033[36m<target>\033[0m\n"} \
		/^[a-zA-Z0-9_-]+:.*##/ { printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2 } \
		/^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) }' $(MAKEFILE_LIST)

##@ Development

.PHONY: build
build: ## Build Ringo for the current platform in bin/
	mkdir -p bin
	CGO_ENABLED=0 $(GO) build $(BUILD_FLAGS) $(VERSION_LDFLAGS) -o bin/ringo$$($(GO) env GOEXE) .

.PHONY: dist
dist: ## Build six version-suffixed Linux, macOS and Windows binaries in dist/
	mkdir -p dist
	set -e; suffix=$$(printf '%s' "$$RINGO_VERSION" | LC_ALL=C tr -c 'a-zA-Z0-9._+-' '-'); \
	for os in linux darwin windows; do \
		ext=''; if [ "$$os" = windows ]; then ext=.exe; fi; \
		for arch in amd64 arm64; do \
			GOOS=$$os GOARCH=$$arch CGO_ENABLED=0 $(GO) build $(BUILD_FLAGS) $(VERSION_LDFLAGS) -o "dist/ringo-$$os-$$arch-$$suffix$$ext" .; \
		done; \
	done

##@ Installation

.PHONY: install
install: build ## Build Ringo and install it in PREFIX/bin (default /usr/local/bin; may need sudo)
	sudo install -d $(PREFIX)/bin
	sudo install -m 0755 bin/ringo $(PREFIX)/bin/ringo

.PHONY: uninstall
uninstall: ## Remove Ringo from PREFIX/bin (default /usr/local/bin; may need sudo)
	sudo rm -f $(PREFIX)/bin/ringo

##@ Quality

.PHONY: format-check
format-check: ## Check Go formatting
	@files="$$($(GOFMT) -l .)" && { [ -z "$$files" ] || { echo "Needs gofmt: $$files"; exit 1; }; }

.PHONY: vet
vet: ## Run Go vet
	$(GO) vet ./...

.PHONY: test
test: ## Run unit and integration tests
	$(GO) test ./...

.PHONY: vulnerability-scan
vulnerability-scan: ## Scan the project for vulnerabilities
	@echo "Security check..."
	@if command -v osv-scanner >/dev/null 2>&1; then \
			osv-scanner scan ./; \
	else \
			$(GO) install github.com/google/osv-scanner/v2/cmd/osv-scanner@latest; \
	fi

.PHONY: check
check: format-check vet test vulnerability-scan ## Check formatting, vet and tests
