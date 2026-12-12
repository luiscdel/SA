# syntax=docker/dockerfile:1

# Debe coincidir con la directiva `go` de go.mod (si go.mod pide una versión mayor, súbanla aquí).
ARG GO_VERSION=1.27.4

# ---------- Etapa 1: compilación ----------
FROM golang:${GO_VERSION}-alpine AS compilacion

WORKDIR /src

# Dependencias primero para aprovechar la caché de capas
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/
# Código generado por buf (debe existir antes de construir: `make proto` o versionar gen/)
COPY gen/ ./gen/
# Migraciones y esquemas Avro se embeben en el binario con go:embed (la imagen final no tiene shell)
COPY migrations/ ./migrations/
COPY schemas/ ./schemas/

# timetzdata: embebe zonas horarias para no depender de /usr/share/zoneinfo
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -tags timetzdata -ldflags="-s -w" \
      -o /out/monolito ./cmd/monolito

# ---------- Etapa 2: imagen final mínima ----------
# distroless/static incluye certificados CA, zoneinfo y el usuario no-root 65532
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=compilacion /out/monolito /monolito

ENV TICKETERA_GRPC_ADDR=:50051
EXPOSE 50051

USER 65532:65532
# El healthcheck se define en docker-compose.yml: `/monolito healthcheck`
ENTRYPOINT ["/monolito"]