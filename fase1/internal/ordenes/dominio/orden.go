// Package dominio contiene la entidad Orden y su máquina de estados
// (docs/estados-y-saga.md §2). Solo importa la librería estándar.
package dominio

import (
	"errors"
	"fmt"
	"time"
)

// Errores de dominio de Órdenes.
//
//	ErrOrdenNoEncontrada    -> NOT_FOUND
//	ErrReservaNoEncontrada  -> NOT_FOUND
//	ErrReservaAjena         -> PERMISSION_DENIED
//	ErrReservaNoVigente     -> FAILED_PRECONDITION (expirada, liberada o confirmada)
//	ErrAccesoDenegado       -> PERMISSION_DENIED (orden de otro comprador)
//	ErrTransicionInvalida   -> uso interno de consumidores: se registra y se confirma el offset
//	ErrArgumentoInvalido    -> INVALID_ARGUMENT
var (
	ErrOrdenNoEncontrada   = errors.New("ordenes: orden no encontrada")
	ErrReservaNoEncontrada = errors.New("ordenes: reserva no encontrada")
	ErrReservaAjena        = errors.New("ordenes: la reserva pertenece a otro comprador")
	ErrReservaNoVigente    = errors.New("ordenes: la reserva no está vigente")
	ErrAccesoDenegado      = errors.New("ordenes: acceso denegado a la orden")
	ErrTransicionInvalida  = errors.New("ordenes: transición de estado inválida")
	ErrArgumentoInvalido   = errors.New("ordenes: argumento inválido")
)

type EstadoOrden string

const (
	EstadoPendiente  EstadoOrden = "PENDIENTE"
	EstadoPagada     EstadoOrden = "PAGADA"
	EstadoCompletada EstadoOrden = "COMPLETADA"
	EstadoRechazada  EstadoOrden = "RECHAZADA"
	EstadoCancelada  EstadoOrden = "CANCELADA"
)

// EsFinal indica que la orden ya no cambia.
func (e EstadoOrden) EsFinal() bool {
	return e == EstadoCompletada || e == EstadoRechazada || e == EstadoCancelada
}

type MotivoRechazo string

const (
	MotivoTarjetaRebotada     MotivoRechazo = "TARJETA_REBOTADA"
	MotivoFondosInsuficientes MotivoRechazo = "FONDOS_INSUFICIENTES"
	MotivoReservaExpirada     MotivoRechazo = "RESERVA_EXPIRADA"
	MotivoDesconocido         MotivoRechazo = "DESCONOCIDO"
)

// Boleto es el comprobante con QR que emite Notificaciones.
type Boleto struct {
	ID        string
	CodigoQR  string
	EmitidoEn time.Time
}

// Orden es la vista de la Saga: su estado resume cómo va la compra.
type Orden struct {
	ID              string
	ReservaID       string
	CompradorID     string
	EventoID        string
	ZonaID          string
	Cantidad        int
	MontoCentavos   int64
	Moneda          string
	TarjetaUltimos4 string
	Estado          EstadoOrden
	MotivoRechazo   MotivoRechazo // solo si Estado == RECHAZADA
	Boleto          *Boleto       // solo si Estado == COMPLETADA
	ReservaExpiraEn time.Time
	CreadaEn        time.Time
	ActualizadaEn   time.Time
}

// NuevaOrden crea una orden PENDIENTE con el monto ya congelado.
func NuevaOrden(id, reservaID, compradorID, eventoID, zonaID string, cantidad int,
	montoCentavos int64, moneda, tarjetaUltimos4 string, reservaExpiraEn, ahora time.Time) (Orden, error) {

	switch {
	case id == "" || reservaID == "" || compradorID == "" || eventoID == "" || zonaID == "":
		return Orden{}, fmt.Errorf("%w: ids obligatorios", ErrArgumentoInvalido)
	case cantidad <= 0:
		return Orden{}, fmt.Errorf("%w: cantidad debe ser positiva", ErrArgumentoInvalido)
	case montoCentavos <= 0 || moneda == "":
		return Orden{}, fmt.Errorf("%w: monto y moneda obligatorios", ErrArgumentoInvalido)
	case !cuatroDigitos(tarjetaUltimos4):
		return Orden{}, fmt.Errorf("%w: tarjeta_ultimos4 debe tener 4 dígitos", ErrArgumentoInvalido)
	}
	ahora = ahora.UTC()
	return Orden{
		ID: id, ReservaID: reservaID, CompradorID: compradorID, EventoID: eventoID, ZonaID: zonaID,
		Cantidad: cantidad, MontoCentavos: montoCentavos, Moneda: moneda, TarjetaUltimos4: tarjetaUltimos4,
		Estado: EstadoPendiente, ReservaExpiraEn: reservaExpiraEn.UTC(), CreadaEn: ahora, ActualizadaEn: ahora,
	}, nil
}

// MarcarPagada: PENDIENTE -> PAGADA (PagoAprobado).
func (o *Orden) MarcarPagada(ahora time.Time) error {
	return o.transicionar(EstadoPendiente, EstadoPagada, ahora)
}

// Rechazar: PENDIENTE -> RECHAZADA (PagoRechazado). Guarda el motivo.
func (o *Orden) Rechazar(motivo MotivoRechazo, ahora time.Time) error {
	if err := o.transicionar(EstadoPendiente, EstadoRechazada, ahora); err != nil {
		return err
	}
	if motivo == "" {
		motivo = MotivoDesconocido
	}
	o.MotivoRechazo = motivo
	return nil
}

// Cancelar: PENDIENTE -> CANCELADA (ReservaExpirada).
func (o *Orden) Cancelar(ahora time.Time) error {
	return o.transicionar(EstadoPendiente, EstadoCancelada, ahora)
}

// Completar: PAGADA -> COMPLETADA (BoletoEmitido). Guarda el boleto.
func (o *Orden) Completar(b Boleto, ahora time.Time) error {
	if b.ID == "" || b.CodigoQR == "" {
		return fmt.Errorf("%w: boleto incompleto", ErrArgumentoInvalido)
	}
	if err := o.transicionar(EstadoPagada, EstadoCompletada, ahora); err != nil {
		return err
	}
	o.Boleto = &b
	return nil
}

// transicionar solo cambia si el estado actual es el esperado; si no, el
// estado queda intacto y se devuelve ErrTransicionInvalida (ADR-0008).
func (o *Orden) transicionar(desde, hacia EstadoOrden, ahora time.Time) error {
	if o.Estado != desde {
		return fmt.Errorf("%w: %s -> %s", ErrTransicionInvalida, o.Estado, hacia)
	}
	o.Estado = hacia
	o.ActualizadaEn = ahora.UTC()
	return nil
}

func cuatroDigitos(s string) bool {
	if len(s) != 4 {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
