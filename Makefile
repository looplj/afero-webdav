.DEFAULT_GOAL := help

ifneq (,$(wildcard .env))
include .env
export $(shell sed -n 's/^\([^#= ][^=]*\)=.*/\1/p' .env)
endif

CLI_ARGS ?=

.PHONY: help bingo pre-test post-test lint test run-test run-example

help:
	@echo "Available targets:"
	@echo "  pre-test     Start WebDAV test server"
	@echo "  post-test    Stop WebDAV test server"
	@echo "  lint         Run golangci-lint"
	@echo "  test         Run tests with pre/post hooks"
	@echo "  run-test     Run go test"
	@echo "  run-example  Run example CLI"

pre-test:
	@echo "Starting test WebDAV server"
	@if docker ps --format '{{.Names}}' | grep -q '^webdavtest$$'; then \
		echo "webdavtest container already running"; \
	else \
		mkdir -p /tmp/webdav-data && \
		docker run --rm -d --name webdavtest \
			-p 6065:6065 \
			-v /tmp/webdav-data:/data \
			-v $(PWD)/contrib/docker/webdav-config.yml:/config.yml:ro \
			ghcr.io/hacdias/webdav:latest --config /config.yml; \
		sleep 2; \
	fi

post-test:
	@echo "Stopping test WebDAV server"
	@docker kill webdavtest >/dev/null 2>&1 || true
	@rm -rf /tmp/webdav-data 2>/dev/null || true

run-test:
	@WEBDAV_URL=http://127.0.0.1:6065 WEBDAV_USER=admin WEBDAV_PASSWORD=admin go test -cover -covermode=atomic -v ./... $(CLI_ARGS)

run-example:
	@go run ./example/main.go $(CLI_ARGS)

test: pre-test
	@set -euo pipefail; \
	cleanup() { $(MAKE) --no-print-directory post-test; }; \
	trap cleanup EXIT INT TERM; \
	$(MAKE) --no-print-directory run-test CLI_ARGS="$(CLI_ARGS)"; \
	trap - EXIT INT TERM; \
	cleanup
