.PHONY: all ui build test lint run seed token docker clean

all: build

ui:
	cd web && pnpm install --frozen-lockfile && pnpm run build

# The UI has to exist before the Go build: internal/ui/dist is embedded.
build: ui
	go build -o lighten ./cmd/lighten

test:
	go test ./...
	cd web && pnpm run typecheck

lint:
	go vet ./...

run: build
	./lighten serve

seed: build
	./lighten seed

token: build
	./lighten token --login local --scope mcp --label "claude code"

docker:
	docker build -t lighten:dev .

clean:
	rm -f lighten lighten.exe
	rm -rf internal/ui/dist/assets
