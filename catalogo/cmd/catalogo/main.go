package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/NelsonCun/GRUPO18_SOFTWARE_AVANZADO/catalogo/internal/api"
	"github.com/NelsonCun/GRUPO18_SOFTWARE_AVANZADO/catalogo/internal/eventos"
	"github.com/NelsonCun/GRUPO18_SOFTWARE_AVANZADO/catalogo/internal/seguridad"
)

func main() {
	if err := ejecutar(); err != nil {
		slog.Error("el catálogo no pudo continuar", "error", err)
		os.Exit(1)
	}
}

func ejecutar() error {
	ctx, cancelar := context.WithCancel(context.Background())
	defer cancelar()

	verificador, err := seguridad.NuevoVerificadorJWKS(
		ctx,
		os.Getenv("CATALOGO_JWT_ISSUER"),
		os.Getenv("CATALOGO_JWT_AUDIENCE"),
		os.Getenv("CATALOGO_JWKS_URL"),
	)
	if err != nil {
		return err
	}

	direccion := os.Getenv("CATALOGO_HTTP_ADDR")
	if direccion == "" {
		direccion = "127.0.0.1:8081"
	}

	servidor := &http.Server{
		Addr:              direccion,
		Handler:           api.NuevasRutas(&eventos.Almacen{}, verificador),
		ReadHeaderTimeout: 5 * time.Second,
	}

	slog.Info("iniciando catálogo", "direccion", direccion)
	return servidor.ListenAndServe()
}
