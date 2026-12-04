FROM golang:1.22-alpine AS compilacion

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 go build -trimpath -o /out/catalogo ./cmd/catalogo

FROM scratch

COPY --from=compilacion /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=compilacion /out/catalogo /catalogo

USER 65532:65532
ENV CATALOGO_HTTP_ADDR=:8081
EXPOSE 8081
ENTRYPOINT ["/catalogo"]
