package dominio

import "fmt"

// ZonaAforo es el agregado de aforo de una zona del festival.
// Invariante: Reservados + Vendidos <= Capacidad (también protegida por un
// CHECK en la base de datos, ADR-0006).
type ZonaAforo struct {
	ID         string
	EventoID   string // UUID lógico del evento en Catálogo (sin foreign key)
	Nombre     string
	Capacidad  int
	Reservados int
	Vendidos   int
}

// Disponibles devuelve los cupos que todavía se pueden reservar.
func (z ZonaAforo) Disponibles() int {
	return z.Capacidad - z.Reservados - z.Vendidos
}

// InvarianteOK indica si el estado de la zona respeta el aforo.
func (z ZonaAforo) InvarianteOK() bool {
	return z.Capacidad >= 0 && z.Reservados >= 0 && z.Vendidos >= 0 &&
		z.Reservados+z.Vendidos <= z.Capacidad
}

// Los tres métodos siguientes son la regla de negocio expresada sobre un valor
// en memoria. Sirven para pruebas de dominio y para el adaptador en memoria.
//
// Aplica la misma regla de forma atómica con un único
// UPDATE condicional. Leer, comprobar y escribir en dos pasos es la condición
// de carrera que se está evitando.

// Reservar toma n cupos si caben.
func (z *ZonaAforo) Reservar(n int) error {
	if n <= 0 {
		return ErrCantidadInvalida
	}
	if z.Reservados+z.Vendidos+n > z.Capacidad {
		return ErrAforoAgotado
	}
	z.Reservados += n
	return nil
}

// ConfirmarVenta pasa n cupos de reservados a vendidos (PagoAprobado).
func (z *ZonaAforo) ConfirmarVenta(n int) error {
	if n <= 0 {
		return ErrCantidadInvalida
	}
	if z.Reservados < n {
		return fmt.Errorf("%w: confirmar %d con %d reservados", ErrInvarianteViolada, n, z.Reservados)
	}
	z.Reservados -= n
	z.Vendidos += n
	return nil
}

// LiberarReservados devuelve n cupos reservados (PagoRechazado o expiración).
func (z *ZonaAforo) LiberarReservados(n int) error {
	if n <= 0 {
		return ErrCantidadInvalida
	}
	if z.Reservados < n {
		return fmt.Errorf("%w: liberar %d con %d reservados", ErrInvarianteViolada, n, z.Reservados)
	}
	z.Reservados -= n
	return nil
}
