APP_NAME              := budget-dashboard
BUILD_DIR             := .local/builds
PLATFORMS             := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64
GOLANGCI_LINT_VERSION := v2.13.2
GOLANGCI_LINT         := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
GOVULNCHECK_VERSION   := v1.8.0
GREMLINS_VERSION      := v0.9.2
GREMLINS              := go run github.com/go-gremlins/gremlins/cmd/gremlins@$(GREMLINS_VERSION)
GO_VERSION            := $(shell awk '/^go /{print $$2}' go.mod)

.PHONY: all build clean format install lint test test-mutation update

all: lint test build

# Formatting

.PHONY: format-yamlfmt format-gofumpt

format-yamlfmt:
	yamlfmt .

format-gofumpt:
	$(GOLANGCI_LINT) fmt ./...

format: format-yamlfmt format-gofumpt

# Linting

.PHONY: lint-yamlfmt lint-yamllint lint-actionlint lint-shellcheck lint-golangci-lint lint-go-mod lint-govulncheck

lint-yamlfmt:
	yamlfmt -lint .

lint-yamllint:
	yamllint .

lint-actionlint:
	actionlint

lint-shellcheck:
	find . \( -path '*/.git' -o -path '*/.local' \) -prune -o -name '*.sh' -exec shellcheck {} +

lint-golangci-lint:
	$(GOLANGCI_LINT) run ./...

lint-go-mod:
	go mod tidy && git diff --exit-code -- go.mod go.sum

lint-govulncheck:
	GOTOOLCHAIN=go$(GO_VERSION) go run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...

lint: lint-yamlfmt lint-yamllint lint-actionlint lint-shellcheck lint-golangci-lint lint-go-mod lint-govulncheck

# Building

build:
	@mkdir -p $(BUILD_DIR)
	@for platform in $(PLATFORMS); do \
		os=$${platform%/*}; \
		arch=$${platform#*/}; \
		printf 'Building %s-%s-%s\n' "$(APP_NAME)" "$${os}" "$${arch}"; \
		CGO_ENABLED=0 GOOS=$${os} GOARCH=$${arch} \
			go build -trimpath -o $(BUILD_DIR)/$(APP_NAME)-$${os}-$${arch} ./cmd/$(APP_NAME); \
	done

install:
	go install ./...

# Testing

test:
	go test -race -count=1 ./...

test-mutation:
	$(GREMLINS) unleash --diff origin/main

# Dependencies

update:
	go get -u
	go mod tidy

# Local Data

clean:
	rm -rf .local/
