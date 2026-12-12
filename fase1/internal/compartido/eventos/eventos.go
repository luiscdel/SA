// Package eventos define el puerto de salida para publicar eventos de dominio.
package eventos

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Evento es un hecho de dominio listo para persistirse en la outbox.
type Evento struct {
	ID         uuid.UUID // = evento_id del sobre Avro; clave de idempotencia
	Tipo       string    // "ReservaCreada", ...
	Topico     string    // "inventario.reserva-creada"
	Clave      string    // reserva_id u orden_id (clave de partición)
	Datos      any       // struct generado a partir del .avsc
	OcurridoEn time.Time
}

// Publicador inserta el evento en la outbox DENTRO de la transacción del ctx.
// Nunca habla con Kafka directamente (ADR-0009).
type Publicador interface {
	Publicar(ctx context.Context, ev Evento) error
}
