.PHONY: all ui build test lint run seed docker docker-multiarch clean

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

docker:
	docker build -t lightmap:dev .

# What the release workflow does, for trying it locally. Needs `docker buildx create --use` once.
docker-multiarch:
	docker buildx build --platform linux/amd64,linux/arm64 -t jorgelhd94/lightmap:dev .

clean:
	rm -f lightmap lightmap.exe
	rm -rf internal/ui/dist/assets
