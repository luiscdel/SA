SHELL := /bin/bash

# Rutas de herramientas instaladas con `go install`.
GOBIN := $(shell go env GOPATH)/bin
export PATH := $(GOBIN):$(PATH)

.PHONY: help proto lint test test-integracion up down reset test-carga

help:
	@echo "Objetivos disponibles:"
	@echo "  make proto             genera gen/go con buf (lint + generate)"
	@echo "  make lint              corre golangci-lint"
	@echo "  make test              pruebas unitarias"
	@echo "  make test-integracion  pruebas con testcontainers (build tag integracion)"
	@echo "  make up                levanta el entorno con Docker Compose"
	@echo "  make down              detiene el entorno"
	@echo "  make reset             recrea el entorno desde cero (down -v && up)"
	@echo "  make test-carga        script de 200 solicitudes (pendiente, Bloque 4)"

proto:
	cd proto && buf lint && buf generate

lint:
	golangci-lint run ./...

test:
	go test ./...

test-integracion:
	go test -tags=integracion ./...

up:
	docker compose up --build -d

down:
	docker compose down

reset:
	docker compose down -v && docker compose up --build -d

test-carga:
	@echo "Pendiente: script de carga del Bloque 4 (carril B)."
