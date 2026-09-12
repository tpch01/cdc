GO      := go
TAILWIND_URL := https://github.com/tailwindlabs/tailwindcss/releases/latest/download/tailwindcss-macos-arm64
TAILWIND := tools/tailwindcss

.PHONY: all css build run test vet fmt tidy clean

all: build

tools/tailwindcss:
	@mkdir -p tools
	curl -sL $(TAILWIND_URL) -o $(TAILWIND)
	chmod +x $(TAILWIND)

css: tools/tailwindcss
	./$(TAILWIND) -i web/static/css/input.css -o web/static/css/style.css --minify

build: css
	$(GO) build -o cdc ./cmd/server

run: build
	./cdc

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	$(GO) fmt ./...

tidy:
	$(GO) mod tidy

clean:
	rm -f cdc web/static/css/style.css