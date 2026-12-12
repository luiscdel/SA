// Command monolito es la raíz de composición del monolito modular.
//
// El cableado de adaptadores y casos de uso se agrega en etapas posteriores
// (roadmap Carril A). Por ahora solo implementa el subcomando `healthcheck`,
// que usa el healthcheck de Docker Compose.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		if err := healthcheck(context.Background()); err != nil {
			fmt.Fprintln(os.Stderr, "healthcheck:", err)
			os.Exit(1)
		}
		return
	}

	// Etapa 1+: aquí se arranca el servidor gRPC y se cablean los módulos.
}

// healthcheck consulta grpc.health.v1 y devuelve un error si el servicio no
// está SERVING. El binario final no tiene shell, por eso vive en el binario.
func healthcheck(ctx context.Context) error {
	addr := os.Getenv("TICKETERA_GRPC_ADDR")
	if addr == "" {
		addr = ":50051"
	}
	if strings.HasPrefix(addr, ":") {
		addr = "localhost" + addr
	}

	ctx, cancelar := context.WithTimeout(ctx, 3*time.Second)
	defer cancelar()

	conexion, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return fmt.Errorf("crear conexión a %s: %w", addr, err)
	}
	defer func() { _ = conexion.Close() }()

	respuesta, err := healthpb.NewHealthClient(conexion).Check(
		ctx, &healthpb.HealthCheckRequest{},
	)
	if err != nil {
		return fmt.Errorf("consultar salud de %s: %w", addr, err)
	}
	if respuesta.GetStatus() != healthpb.HealthCheckResponse_SERVING {
		return fmt.Errorf("estado de %s: %s", addr, respuesta.GetStatus())
	}
	return nil
}
