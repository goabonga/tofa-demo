# SPDX-License-Identifier: MIT
# Copyright (c) 2026 Chris <goabonga@pm.me>

GO ?= go

.PHONY: help build test
.DEFAULT_GOAL := help

help: ## Show the targets.
	@awk 'BEGIN {FS = ":.*## "} /^[a-z-]+:.*## / {printf "  %-6s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the provider for this computer into bin/.
	cd provider && $(GO) build -trimpath -o ../bin/terraform-provider-demo .

test: ## Check the format of the sources and run the tests.
	cd provider && test -z "$$(gofmt -l .)" && $(GO) vet ./... && $(GO) test ./...
