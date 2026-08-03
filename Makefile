.PHONY: all ui build test lint run seed token docker clean

all: build

ui:
	cd web && pnpm install --frozen-lockfile && pnpm run build

# The UI has to exist before the Go build: internal/ui/dist is embedded.
build: ui
	go build -o lightmap ./cmd/lightmap

test:
	go test ./...
	cd web && pnpm run typecheck

lint:
	go vet ./...

run: build
	./lightmap serve

seed: build
	./lightmap seed

token: build
	./lightmap token --login local --scope mcp --label "claude code"

docker:
	docker build -t lightmap:dev .

clean:
	rm -f lightmap lightmap.exe
	rm -rf internal/ui/dist/assets
