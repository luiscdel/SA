// Package tx define el puerto de transacciones transversal.
package tx

import "context"

// Gestor ejecuta fn dentro de una transacción.
//
// La transacción viaja en ctx: los repositorios la obtienen con la
// implementación de Ejecutor y no abren transacciones propias.
type Gestor interface {
	EnTransaccion(ctx context.Context, fn func(ctx context.Context) error) error
}
