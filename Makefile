GO       := go
TAILWIND := tools/tailwindcss

UNAME_S := $(shell uname -s | tr '[:upper:]' '[:lower:]')
UNAME_M := $(shell uname -m)

ifneq ($(filter darwin,$(UNAME_S)),)
	TW_OS := macos
else ifneq ($(filter linux,$(UNAME_S)),)
	TW_OS := linux
else ifneq ($(filter mingw% msys% cygwin%,$(UNAME_S)),)
	TW_OS := windows
else
	TW_OS := unsupported
endif

ifneq ($(filter x86_64 amd64,$(UNAME_M)),)
	TW_ARCH := x64
else ifneq ($(filter arm64 aarch64,$(UNAME_M)),)
	TW_ARCH := arm64
else
	TW_ARCH := unsupported
endif

TW_ASSET := tailwindcss-$(TW_OS)-$(TW_ARCH)
ifeq ($(TW_OS),windows)
	TW_ASSET := $(TW_ASSET).exe
endif

TAILWIND_BIN := $(TAILWIND)
ifeq ($(TW_OS),windows)
	TAILWIND_BIN := $(TAILWIND).exe
endif

TAILWIND_URL := https://github.com/tailwindlabs/tailwindcss/releases/latest/download/$(TW_ASSET)

.PHONY: all css build run test test-race vet fmt tidy clean verify hooks

all: build

tools/tailwindcss:
	@if [ "$(TW_OS)" = "unsupported" ] || [ "$(TW_ARCH)" = "unsupported" ]; then \
		echo "Plataforma no soportada para Tailwind standalone: $$(uname -s) $$(uname -m)"; \
		echo "Assets oficiales: linux-x64, linux-arm64, macos-x64, macos-arm64, windows-x64."; \
		echo "Descargalo a mano y guardalo como $(TAILWIND_BIN)."; \
		exit 1; \
	fi
	@mkdir -p tools
	@echo "Descargando $(TW_ASSET) para $$(uname -s) $$(uname -m)..."
	curl -sL "$(TAILWIND_URL)" -o "$(TAILWIND_BIN)"
	chmod +x "$(TAILWIND_BIN)"

css: tools/tailwindcss
	@echo "Generando web/static/css/style.css..."
	./$(TAILWIND_BIN) -i web/static/css/input.css -o web/static/css/style.css --minify

build: css
	$(GO) build -o cdc ./cmd/server

run: build
	./cdc

test:
	$(GO) test ./...

test-race:
	$(GO) test -race ./...

vet:
	$(GO) vet ./...

fmt:
	$(GO) fmt ./...

tidy:
	$(GO) mod tidy

verify: vet test-race build
	@echo "verify: ok"

hooks:
	git config core.hooksPath .githooks
	@echo "hooks: activados (.githooks/pre-commit)"

clean:
	rm -f cdc web/static/css/style.css