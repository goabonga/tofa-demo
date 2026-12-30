# SPDX-License-Identifier: MIT
# Copyright (c) 2026 Chris <goabonga@pm.me>

GO ?= go
PLATFORMS := linux_amd64 linux_arm64

.PHONY: help build test dist
.DEFAULT_GOAL := help

help: ## Show the targets.
	@awk 'BEGIN {FS = ":.*## "} /^[a-z-]+:.*## / {printf "  %-6s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the provider for this computer into bin/.
	cd provider && $(GO) build -trimpath -o ../bin/terraform-provider-demo .

test: ## Check the format of the sources and run the tests.
	cd provider && test -z "$$(gofmt -l .)" && $(GO) vet ./... && $(GO) test ./...

dist: ## Build the archives of a version and their sums into dist/, with VERSION=1.2.3.
	@echo '$(VERSION)' | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?$$' || { echo "give the version, such as make dist VERSION=1.2.3" >&2; exit 1; }
	cd provider && for platform in $(PLATFORMS); do \
		CGO_ENABLED=0 GOOS=$${platform%_*} GOARCH=$${platform#*_} $(GO) build -trimpath -buildvcs=false -ldflags '-s -w -X main.version=$(VERSION)' \
			-o ../bin/$$platform/terraform-provider-demo_v$(VERSION) . || exit 1; \
	done
	cd provider && $(GO) run ./tools/archive ../bin ../dist $(VERSION) $(PLATFORMS)
	cd dist && sha256sum -c terraform-provider-demo_$(VERSION)_SHA256SUMS
