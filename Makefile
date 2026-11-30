VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo 2.0.0-dev)

.PHONY: build build-web build-kioskd build-kiosk test test-web vet check-boundaries check-openapi clean

build: build-web build-kioskd build-kiosk

build-web:
	cd apps/web && npm run build

test-web:
	cd apps/web && npm test
	node --test packaging/npm/cli/install.test.mjs

build-kioskd:
	@mkdir -p bin
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.Version=$(VERSION)" -o bin/kioskd ./cmd/kioskd

build-kiosk:
	@mkdir -p bin
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X github.com/du0wen/kiosk/internal/cli.Version=$(VERSION)" -o bin/kiosk ./cmd/kiosk

test:
	go test -v ./...

vet:
	go vet ./...

check-boundaries:
	@echo "Checking package import boundaries..."
	@for pkg in ./cmd/kiosk ./internal/cli ./pkg/client; do \
		if go list -f '{{join .Deps "\n"}}' $$pkg | grep -q "github.com/du0wen/kiosk/internal/server"; then \
			echo "ERROR: $$pkg must not depend on internal/server"; \
			exit 1; \
		fi; \
	done
	@for pair in "api:mcp" "api:serving" "mcp:api" "mcp:serving" "serving:api" "serving:mcp"; do \
		src=$${pair%%:*}; dst=$${pair##*:}; \
		if go list -f '{{join .Imports "\n"}}' ./internal/server/$$src | grep -q "github.com/du0wen/kiosk/internal/server/$$dst"; then \
			echo "ERROR: internal/server/$$src must not import internal/server/$$dst"; \
			exit 1; \
		fi; \
	done
	@echo "Package boundaries OK."

check-openapi:
	go test -v ./api/...

clean:
	rm -rf bin dist coverage.out apps/web/dist/assets apps/web/dist/index.html
