.PHONY: help dev-server build-server test-server dev-client build-client typecheck fmt vet scan openapi gen-api clean

help:
	@echo "TV-Stream"
	@echo ""
	@echo "  make dev-server    Arranca el servidor en :8080 con config.dev.yaml"
	@echo "  make build-server  Compila el binario en bin/tvstreamd"
	@echo "  make test-server   Ejecuta los tests de Go"
	@echo "  make dev-client    Arranca el cliente Electron (requiere servidor)"
	@echo "  make build-client  Compila el cliente Electron"
	@echo "  make typecheck     Typecheck de los paquetes TypeScript"
	@echo "  make scan          Lanza un escaneo contra el servidor en marcha"
	@echo "  make openapi       Genera openapi.json desde el servidor"
	@echo "  make gen-api       Genera los tipos TypeScript desde openapi.json"
	@echo "  make fmt           Formatea el código Go"
	@echo "  make vet           Ejecuta go vet"

dev-server:
	cd apps/server && go run ./cmd/tvstreamd --config ./config.dev.yaml

build-server:
	mkdir -p bin
	cd apps/server && go build -o ../../bin/tvstreamd ./cmd/tvstreamd

test-server:
	cd apps/server && go test ./...

dev-client:
	pnpm --filter @tvstream/client dev

build-client:
	pnpm --filter @tvstream/client build

typecheck:
	pnpm typecheck

fmt:
	cd apps/server && gofmt -w .

vet:
	cd apps/server && go vet ./...

scan:
	curl -s -X POST "http://127.0.0.1:8080/api/v1/library/scan"; echo

openapi:
	mkdir -p packages/shared/src/generated
	cd apps/server && go run ./cmd/tvstreamd --config ./config.dev.yaml --print-openapi > ../../openapi.json

gen-api:
	pnpm gen:api

clean:
	rm -rf bin apps/server/.data openapi.json
