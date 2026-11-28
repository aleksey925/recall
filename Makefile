VERSION ?= 0.0.0
LDFLAGS = -ldflags "-s -w -X main.revision=$(VERSION)"
BUILD_FLAGS = -trimpath

BINARY ?= recall
DIST_DIR = dist
BIN_PATH = $(DIST_DIR)/$(BINARY)

TEST_TIMEOUT = 20m

DOCKER_ARGS=--build-arg VERSION=$(VERSION)
DOCKER_IMAGE = ghcr.io/aleksey925/recall

.PHONY: deps ui gzassets build snapshot run e2e test test-web test-gzassets race cover lint img

img:
	@DOCKER_BUILDKIT=1 docker build $(DOCKER_ARGS) -t $(DOCKER_IMAGE):$(VERSION) .

deps:
	@go mod tidy
	@go mod vendor
	@cd web && npm i --no-audit --no-fund
	@cd e2e && npm i --no-audit --no-fund && npx playwright install chromium webkit

ui:
	@cd web && npm i --no-audit --no-fund && npm run build

# the assets compressed, for a binary that embeds them that way. They are not
# committed: a build without the gzassets tag embeds the files as they are,
# which is what keeps go install working
gzassets:
	@go run ./internal/gzassets/pack

build: gzassets
	@CGO_ENABLED=0 go build $(BUILD_FLAGS) -tags gzassets $(LDFLAGS) -o $(BIN_PATH) ./cmd/recall

snapshot:
	@goreleaser release --snapshot --skip=publish --clean

run:
	go run ./cmd/recall serve \
    --listen=:7373 \
    --data-dir=./var \
    --auth.users=alice:alice,bob:bob \
    --library.dir=./examples/library

e2e: build
	@cd e2e && npx playwright test

test: test-web
	@go test -timeout $(TEST_TIMEOUT) ./...

test-web:
	@cd web && npm test

test-gzassets: gzassets
	@go test -tags gzassets -timeout $(TEST_TIMEOUT) ./...

race:
	@go test -race -timeout $(TEST_TIMEOUT) ./...

cover:
	go test -race -covermode=atomic -coverprofile=coverage.out.tmp -timeout $(TEST_TIMEOUT) ./...
	grep -v "_mock.go" coverage.out.tmp | grep -v mocks > coverage.out
	@rm -f coverage.out.tmp
	go tool cover -func=coverage.out | tail -1
	@echo "---"
	@echo "HTML report: go tool cover -html=coverage.out"

lint:
	@prek run --all-files
