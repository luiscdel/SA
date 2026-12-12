// Package dominio contiene las entidades del módulo Catálogo. Solo importa la
// librería estándar.
package dominio

import (
	"errors"
	"time"
)

// Errores de dominio de Catálogo.
//
//	ErrEventoNoEncontrado -> NOT_FOUND
//	ErrZonaNoEncontrada   -> NOT_FOUND
//	ErrPaginaInvalida     -> INVALID_ARGUMENT
//	ErrArgumentoInvalido  -> INVALID_ARGUMENT
var (
	ErrEventoNoEncontrado = errors.New("catalogo: evento no encontrado")
	ErrZonaNoEncontrada   = errors.New("catalogo: zona no encontrada")
	ErrPaginaInvalida     = errors.New("catalogo: parámetros de paginación inválidos")
	ErrArgumentoInvalido  = errors.New("catalogo: argumento inválido")
)

// Monto es dinero en la unidad mínima. Nunca decimales (docs/contratos.md §1).
type Monto struct {
	Centavos int64
	Moneda   string // ISO 4217, por ejemplo "GTQ"
}

type Lugar struct {
	ID     string
	Nombre string
	Ciudad string
}

type Fecha struct {
	Inicio time.Time
	Fin    time.Time
}

// ZonaPrecio es el precio por cupo de una zona. La capacidad NO vive aquí: es
// de Inventario (cada módulo es dueño de sus datos).
type ZonaPrecio struct {
	ID       string
	EventoID string
	Nombre   string
	Precio   Monto
}

// Evento es un festival con su lugar, fechas y zonas con precio.
type Evento struct {
	ID     string
	Nombre string
	Lugar  Lugar
	Fechas []Fecha
	Zonas  []ZonaPrecio
}
