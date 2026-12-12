// Package dominio contiene las reglas del módulo Inventario. Solo importa la
package dominio

import "errors"

// Errores de dominio de Inventario. La capa de adaptadores gRPC los traduce a
// códigos (compartido/errores); aquí no se conoce gRPC.
//
//	ErrAforoAgotado         -> RESOURCE_EXHAUSTED
//	ErrZonaNoEncontrada     -> NOT_FOUND
//	ErrEventoNoEncontrado   -> NOT_FOUND
//	ErrReservaNoEncontrada  -> NOT_FOUND
//	ErrTransicionInvalida   -> FAILED_PRECONDITION
//	ErrCantidadInvalida     -> INVALID_ARGUMENT
//	ErrArgumentoInvalido    -> INVALID_ARGUMENT
//	ErrInvarianteViolada    -> INTERNAL (es un bug, no un caso de negocio)
//	ErrClaveDuplicada       -> uso interno: el caso de uso lo resuelve devolviendo la reserva original
var (
	ErrAforoAgotado        = errors.New("inventario: aforo agotado")
	ErrZonaNoEncontrada    = errors.New("inventario: zona no encontrada")
	ErrEventoNoEncontrado  = errors.New("inventario: evento sin zonas")
	ErrReservaNoEncontrada = errors.New("inventario: reserva no encontrada")
	ErrTransicionInvalida  = errors.New("inventario: transición de estado inválida")
	ErrCantidadInvalida    = errors.New("inventario: cantidad inválida")
	ErrArgumentoInvalido   = errors.New("inventario: argumento inválido")
	ErrInvarianteViolada   = errors.New("inventario: invariante de aforo violada")
	ErrClaveDuplicada      = errors.New("inventario: idempotency_key ya usada por este comprador")
)
