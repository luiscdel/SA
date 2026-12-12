// Package aplicacion contiene los casos de uso de Inventario y los puertos que
// necesitan.
//
// Este archivo es el CONTRATO que consume el adaptador gRPC del Carril C.
package aplicacion

import (
	"context"

	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/inventario/dominio"
)

// ReservarCupoCmd es la entrada de ReservarAsiento. El comprador sale del
// token (sub), nunca del cuerpo de la solicitud.
type ReservarCupoCmd struct {
	CompradorID    string
	ZonaID         string
	Cantidad       int
	IdempotencyKey string
}

// ReservarCupo retiene cupos de una zona por el TTL configurado.
//
// Errores: ErrAforoAgotado, ErrZonaNoEncontrada, ErrCantidadInvalida,
// ErrArgumentoInvalido. Repetir (CompradorID, IdempotencyKey) devuelve la
// reserva original sin tocar el aforo.
type ReservarCupo interface {
	Ejecutar(ctx context.Context, cmd ReservarCupoCmd) (dominio.Reserva, error)
}

// ObtenerDisponibilidad devuelve las zonas del evento con sus cupos libres.
// Errores: ErrEventoNoEncontrado (el evento no tiene zonas en Inventario).
type ObtenerDisponibilidad interface {
	Ejecutar(ctx context.Context, eventoID string) ([]dominio.ZonaAforo, error)
}

// ObtenerReserva es la consulta que Órdenes usa por el RPC interno
// InventarioInterno.ObtenerReserva (ADR-0017).
// Errores: ErrReservaNoEncontrada.
type ObtenerReserva interface {
	Ejecutar(ctx context.Context, reservaID string) (dominio.Reserva, error)
}
