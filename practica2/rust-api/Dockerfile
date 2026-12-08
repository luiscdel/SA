# syntax=docker/dockerfile:1

FROM rust:1.99-bookworm AS builder

RUN apt-get update \
    && apt-get install -y --no-install-recommends protobuf-compiler \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY rust-api/Cargo.toml rust-api/Cargo.lock ./rust-api/
COPY rust-api/build.rs ./rust-api/build.rs
COPY proto ./proto
COPY rust-api/src ./rust-api/src

WORKDIR /app/rust-api

RUN cargo build --release --locked

FROM debian:bookworm-slim AS probe

ARG GRPC_HEALTH_PROBE_VERSION=v0.4.28
ARG TARGETARCH=amd64

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl \
    && curl -fsSL -o /grpc_health_probe \
       "https://github.com/grpc-ecosystem/grpc-health-probe/releases/download/${GRPC_HEALTH_PROBE_VERSION}/grpc_health_probe-linux-${TARGETARCH}" \
    && chmod +x /grpc_health_probe \
    && rm -rf /var/lib/apt/lists/*

FROM gcr.io/distroless/cc-debian12:nonroot

COPY --from=builder /app/rust-api/target/release/ticketera-api /usr/local/bin/ticketera-api
COPY --from=probe /grpc_health_probe /usr/local/bin/grpc_health_probe

USER nonroot:nonroot
EXPOSE 50051
ENTRYPOINT ["/usr/local/bin/ticketera-api"]
