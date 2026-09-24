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

TAILWIND_VERSION := 4.3.3
TAILWIND_URL := https://github.com/tailwindlabs/tailwindcss/releases/download/v$(TAILWIND_VERSION)/$(TW_ASSET)

AIR_VERSION := 1.67.4

AIR_OS := $(UNAME_S)
ifneq ($(filter mingw% msys% cygwin%,$(UNAME_S)),)
	AIR_OS := windows
endif

ifneq ($(filter x86_64 amd64,$(UNAME_M)),)
	AIR_ARCH := amd64
else ifneq ($(filter arm64 aarch64,$(UNAME_M)),)
	AIR_ARCH := arm64
else
	AIR_ARCH := unsupported
endif

AIR_ASSET := air_$(AIR_VERSION)_$(AIR_OS)_$(AIR_ARCH)
ifeq ($(AIR_OS),windows)
	AIR_ASSET := $(AIR_ASSET).exe
endif

AIR_BIN := tools/air
ifeq ($(AIR_OS),windows)
	AIR_BIN := $(AIR_BIN).exe
endif

AIR_URL := https://github.com/air-verse/air/releases/download/v$(AIR_VERSION)/$(AIR_ASSET)

.PHONY: all css build run dev seed test test-race vet fmt tidy clean verify hooks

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
	CDC_DEV=1 ./cdc

tools/air:
	@if [ "$(AIR_OS)" = "unsupported" ] || [ "$(AIR_ARCH)" = "unsupported" ]; then \
		echo "Plataforma no soportada para air: $$(uname -s) $$(uname -m)"; \
		echo "Assets oficiales: darwin-amd64, darwin-arm64, linux-amd64, linux-arm64, windows-amd64."; \
		echo "Descargalo a mano y guardalo como $(AIR_BIN)."; \
		exit 1; \
	fi
	@mkdir -p tools
	@echo "Descargando $(AIR_ASSET) para $$(uname -s) $$(uname -m)..."
	curl -sL "$(AIR_URL)" -o "$(AIR_BIN)"
	chmod +x "$(AIR_BIN)"

dev: tools/air
	CDC_DEV=1 ./$(AIR_BIN)

# Reinicia la base local (con backup) para que el próximo make dev/run cargue
# el dataset demo de seed_data.go.
seed:
	@ts=$$(date +%Y%m%d-%H%M%S); \
	if [ -f data/cdc.db ]; then mv data/cdc.db "data/cdc.db.bak-$$ts"; echo "backup: data/cdc.db.bak-$$ts"; fi; \
	rm -f data/cdc.db-wal data/cdc.db-shm; \
	echo "base reiniciada: el próximo make dev/run la siembra con el dataset demo"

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
	rm -f cdc
	@echo "style.css queda: es input de go:embed y va commiteado (regeneralo con make css)."