VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
DATE    ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS  = -s -w \
  -X github.com/Peter08091996/waifu-code/internal/version.Version=$(VERSION) \
  -X github.com/Peter08091996/waifu-code/internal/version.Commit=$(COMMIT) \
  -X github.com/Peter08091996/waifu-code/internal/version.Date=$(DATE)

.PHONY: build install clean dev vet

build:
	go build -ldflags "$(LDFLAGS)" -o waifu-code ./cmd/waifu-code

install:
	go install -ldflags "$(LDFLAGS)" ./cmd/waifu-code

dev:
	go run ./cmd/waifu-code

vet:
	go vet ./...

clean:
	rm -f waifu-code
	rm -rf dist

dist:
	mkdir -p dist
	@for pair in darwin/arm64 darwin/amd64 linux/arm64 linux/amd64 windows/arm64 windows/amd64; do \
		os=$${pair%/*}; arch=$${pair#*/}; \
		ext=""; [ "$$os" = "windows" ] && ext=".exe"; \
		echo "Building $$os/$$arch..."; \
		GOOS=$$os GOARCH=$$arch CGO_ENABLED=0 \
			go build -ldflags "$(LDFLAGS)" \
			-o "dist/waifu-code_$${os}_$${arch}/waifu-code$$ext" \
			./cmd/waifu-code; \
	done
	@cd dist && for d in waifu-code_darwin_* waifu-code_linux_*; do \
		tar -czf "$${d}.tar.gz" -C "$$d" waifu-code; \
	done
	@cd dist && for d in waifu-code_windows_*; do \
		(cd "$$d" && zip -q "../$${d}.zip" waifu-code.exe); \
	done
