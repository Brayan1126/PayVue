# PayVue Backend - Makefile

BINARY := bin/server
ifeq ($(OS),Windows_NT)
	BINARY := bin/server.exe
endif

.PHONY: run build test cover vet clean help

run:            ## Ejecuta la API en el puerto 8080
	go run ./cmd/server

build:          ## Compila el binario en bin/
	go build -o $(BINARY) ./cmd/server

test:           ## Ejecuta todas las pruebas automatizadas
	go test -count=1 ./...

cover:          ## Pruebas con reporte de cobertura (coverage.out)
	go test -count=1 -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

vet:            ## Análisis estático
	go vet ./...

clean:
	rm -rf bin coverage.out

help:
	@echo "make run | build | test | cover | vet | clean"
