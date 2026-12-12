// Package aplicacion contiene los contratos de los casos de uso de Órdenes y los
// puertos que necesita.
//
// Este archivo es el CONTRATO que consume el adaptador gRPC del Carril C.
// Las implementaciones reales de los casos de uso corresponden a las etapas
// posteriores del Carril B.
package aplicacion

import (
	"context"
	"time"

	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/ordenes/dominio"
)

// CrearOrdenCmd: el comprador sale del token, no del cuerpo.
type CrearOrdenCmd struct {
	CompradorID     string
	ReservaID       string
	TarjetaUltimos4 string
	IdempotencyKey  string
}

// CrearOrden valida la reserva (ADR-0017), congela el precio y publica
// OrdenCreada. Una reserva solo puede tener una orden: repetir la llamada sobre
// la misma reserva devuelve la existente.
//
// Errores: ErrReservaNoEncontrada, ErrReservaAjena, ErrReservaNoVigente,
// ErrArgumentoInvalido.
type CrearOrden interface {
	Ejecutar(ctx context.Context, cmd CrearOrdenCmd) (dominio.Orden, error)
}

// Alcance indica qué órdenes puede ver quien consulta.
type Alcance int

const (
	// AlcancePropias: solo órdenes cuyo comprador es el solicitante (rol comprador).
	AlcancePropias Alcance = iota
	// AlcanceTodas: cualquier orden (rol administrador).
	AlcanceTodas
)

// ConsultarOrdenQuery: el adaptador gRPC traduce el rol del token a Alcance.
//
// PENDIENTE DE DECISIÓN: "organizador-staff (sus eventos)" necesita saber qué
// eventos tiene asignados el organizador y el contrato no lo define (¿claim del
// token?). Hasta decidirlo, el staff no tiene un Alcance propio.
type ConsultarOrdenQuery struct {
	OrdenID       string
	SolicitanteID string
	Alcance       Alcance
}

// ConsultarOrden es la vista de la Saga.
// Errores: ErrOrdenNoEncontrada, ErrAccesoDenegado, ErrArgumentoInvalido.
type ConsultarOrden interface {
	Ejecutar(ctx context.Context, q ConsultarOrdenQuery) (dominio.Orden, error)
}

// ---- Puertos hacia otros módulos (ADR-0017) ----
//
// Órdenes los define con SUS tipos; el adaptador (Carril C, por bufconn contra
// InventarioInterno y CatalogoInterno) traduce. Así Órdenes nunca importa a
// Inventario ni a Catálogo.

// ReservaVista es lo mínimo que Órdenes necesita saber de una reserva.
type ReservaVista struct {
	ID          string
	ZonaID      string
	EventoID    string
	CompradorID string
	Cantidad    int
	Estado      string // ACTIVA, CONFIRMADA, LIBERADA, EXPIRADA
	ExpiraEn    time.Time
}

// ConsultaReservas: ErrReservaNoEncontrada si no existe.
type ConsultaReservas interface {
	ObtenerReserva(ctx context.Context, reservaID string) (ReservaVista, error)
}

// ZonaVista es lo mínimo que Órdenes necesita de una zona para congelar precio.
type ZonaVista struct {
	ID             string
	EventoID       string
	PrecioCentavos int64
	Moneda         string
}

type ConsultaZonas interface {
	ObtenerZona(ctx context.Context, zonaID string) (ZonaVista, error)
}
