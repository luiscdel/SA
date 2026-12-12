// Package correlacion propaga el identificador de correlación entre gRPC,
// contexto y Kafka.
package correlacion

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const (
	// ClaveMetadata es la clave de metadata gRPC.
	ClaveMetadata = "x-correlation-id"
	// ClaveEncabezadoKafka es la clave del header de Kafka.
	ClaveEncabezadoKafka = "correlation_id"
)

type clave struct{}

// Con guarda el id en el contexto.
func Con(ctx context.Context, id string) context.Context {
	if id == "" {
		return ctx
	}
	return context.WithValue(ctx, clave{}, id)
}

// De devuelve el id guardado en el contexto, o "" si no existe.
func De(ctx context.Context) string {
	id, _ := ctx.Value(clave{}).(string)
	return id
}

// Asegurar devuelve el id existente o genera uno nuevo y lo guarda en ctx.
func Asegurar(ctx context.Context) (context.Context, string) {
	if id := De(ctx); id != "" {
		return ctx, id
	}
	id := uuid.NewString()
	return Con(ctx, id), id
}

// DesdeMetadata toma x-correlation-id de la metadata gRPC entrante. Si no
// viene, genera uno nuevo. Devuelve el contexto enriquecido y el id.
func DesdeMetadata(ctx context.Context) (context.Context, string) {
	if id := De(ctx); id != "" {
		return ctx, id
	}
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		for _, id := range md.Get(ClaveMetadata) {
			if id = strings.TrimSpace(id); id != "" {
				return Con(ctx, id), id
			}
		}
	}
	return Asegurar(ctx)
}

// InterceptorUnarioServidor propaga el id de la metadata al contexto y lo
// devuelve en la metadata de respuesta.
func InterceptorUnarioServidor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		_ *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		ctx, id := DesdeMetadata(ctx)
		_ = grpc.SetHeader(ctx, metadata.Pairs(ClaveMetadata, id))
		return handler(ctx, req)
	}
}

// InterceptorUnarioCliente añade el id del contexto a la metadata saliente.
func InterceptorUnarioCliente() grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		metodo string,
		req, respuesta any,
		conexion *grpc.ClientConn,
		invocador grpc.UnaryInvoker,
		opciones ...grpc.CallOption,
	) error {
		if id := De(ctx); id != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, ClaveMetadata, id)
		}
		return invocador(ctx, metodo, req, respuesta, conexion, opciones...)
	}
}
