// Package consumidor define el puerto de entrada para procesar mensajes.
package consumidor

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// Mensaje es un evento ya deserializado y listo para el manejador.
type Mensaje struct {
	Topico        string
	Clave         string
	Tipo          string
	CorrelationID string
	EventoID      uuid.UUID
	Datos         any
}

// Manejador procesa un mensaje. Debe ser idempotente (ADR-0010).
type Manejador func(ctx context.Context, m Mensaje) error

var (
	// ErrReintentable marca un error que conviene reintentar (por ejemplo,
	// un evento adelantado). Tras agotar los intentos se envía a la DLQ.
	ErrReintentable = errors.New("reintentable")

	// ErrDescartable marca un error que no tiene sentido reintentar
	// (por ejemplo, un dato inválido). Va directo a la DLQ.
	ErrDescartable = errors.New("descartable")
)
