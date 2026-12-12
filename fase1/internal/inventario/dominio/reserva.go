package dominio

import (
	"fmt"
	"time"
)

// EstadoReserva sigue la máquina de estados de docs/estados-y-saga.md §1.
type EstadoReserva string

const (
	EstadoActiva     EstadoReserva = "ACTIVA"
	EstadoConfirmada EstadoReserva = "CONFIRMADA"
	EstadoLiberada   EstadoReserva = "LIBERADA"
	EstadoExpirada   EstadoReserva = "EXPIRADA"
)

// EsFinal indica que el estado no cambia nunca más.
func (e EstadoReserva) EsFinal() bool {
	return e == EstadoConfirmada || e == EstadoLiberada || e == EstadoExpirada
}

// Reserva es una retención temporal de cupos de una zona.
type Reserva struct {
	ID             string
	ZonaID         string
	EventoID       string // UUID lógico del evento (lo rellena el repositorio desde la zona)
	CompradorID    string // sub del token de Keycloak
	Cantidad       int
	Estado         EstadoReserva
	ExpiraEn       time.Time
	CreadaEn       time.Time
	IdempotencyKey string
}

// NuevaReserva crea una reserva ACTIVA que vence ttl después de ahora.
func NuevaReserva(id, zonaID, eventoID, compradorID string, cantidad int,
	idempotencyKey string, ahora time.Time, ttl time.Duration) (Reserva, error) {

	switch {
	case id == "" || zonaID == "" || compradorID == "":
		return Reserva{}, fmt.Errorf("%w: id, zona y comprador son obligatorios", ErrArgumentoInvalido)
	case idempotencyKey == "":
		return Reserva{}, fmt.Errorf("%w: idempotency_key vacía", ErrArgumentoInvalido)
	case cantidad <= 0:
		return Reserva{}, ErrCantidadInvalida
	case ttl <= 0:
		return Reserva{}, fmt.Errorf("%w: ttl debe ser positivo", ErrArgumentoInvalido)
	}
	ahora = ahora.UTC()
	return Reserva{
		ID:             id,
		ZonaID:         zonaID,
		EventoID:       eventoID,
		CompradorID:    compradorID,
		Cantidad:       cantidad,
		Estado:         EstadoActiva,
		ExpiraEn:       ahora.Add(ttl),
		CreadaEn:       ahora,
		IdempotencyKey: idempotencyKey,
	}, nil
}

// Vigente indica si la reserva sigue ACTIVA y no ha vencido.
func (r Reserva) Vigente(ahora time.Time) bool {
	return r.Estado == EstadoActiva && ahora.Before(r.ExpiraEn)
}

// Confirmar: ACTIVA -> CONFIRMADA (PagoAprobado).
func (r *Reserva) Confirmar() error { return r.transicionar(EstadoConfirmada) }

// Liberar: ACTIVA -> LIBERADA (compensación por PagoRechazado).
func (r *Reserva) Liberar() error { return r.transicionar(EstadoLiberada) }

// Expirar: ACTIVA -> EXPIRADA (job de expiración, único que libera por tiempo).
func (r *Reserva) Expirar() error { return r.transicionar(EstadoExpirada) }

// transicionar solo permite salir de ACTIVA. Un evento repetido o fuera de
// orden produce ErrTransicionInvalida y el estado queda intacto (ADR-0008).
func (r *Reserva) transicionar(destino EstadoReserva) error {
	if r.Estado != EstadoActiva {
		return fmt.Errorf("%w: %s -> %s", ErrTransicionInvalida, r.Estado, destino)
	}
	r.Estado = destino
	return nil
}
