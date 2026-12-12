// Package memoria es un adaptador de Inventario en memoria. Implementa el
// repositorio, la transacción y el publicador (outbox) para pruebas de los
// casos de uso sin infraestructura.
//
// LÍMITE: serializa todo con un mutex, así que NO demuestra que Postgres evite
// la sobreventa. Demuestra que el caso de uso es correcto (idempotencia,
// rollback, mapeo de errores). La prueba contra Postgres real es el script
// scripts/carga_concurrente.
package memoria

import (
	"context"
	"fmt"
	"sync"

	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/inventario/aplicacion"
	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/inventario/dominio"
)

type claveTx struct{}

type claveReserva struct{ comprador, clave string }

// Almacen guarda zonas, reservas y la "outbox" de eventos.
type Almacen struct {
	mu       sync.Mutex
	zonas    map[string]dominio.ZonaAforo
	reservas map[string]dominio.Reserva
	porClave map[claveReserva]string
	outbox   []aplicacion.EventoReservaCreada
}

var (
	_ aplicacion.Repositorio       = (*Almacen)(nil)
	_ aplicacion.EjecutorTx        = (*Almacen)(nil)
	_ aplicacion.PublicadorEventos = (*Almacen)(nil)
)

// NuevoAlmacen crea un almacén con las zonas dadas.
func NuevoAlmacen(zonas ...dominio.ZonaAforo) *Almacen {
	a := &Almacen{
		zonas:    map[string]dominio.ZonaAforo{},
		reservas: map[string]dominio.Reserva{},
		porClave: map[claveReserva]string{},
	}
	for _, z := range zonas {
		a.zonas[z.ID] = z
	}
	return a
}

// bloquear toma el mutex salvo que ya estemos dentro de EnTransaccion, que lo
// tiene tomado durante toda la transacción.
func (a *Almacen) bloquear(ctx context.Context) func() {
	if ctx.Value(claveTx{}) != nil {
		return func() {}
	}
	a.mu.Lock()
	return a.mu.Unlock
}

// EnTransaccion ejecuta fn con rollback completo (zonas, reservas y outbox) si
// devuelve error.
func (a *Almacen) EnTransaccion(ctx context.Context, fn func(ctx context.Context) error) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	zonas := make(map[string]dominio.ZonaAforo, len(a.zonas))
	for k, v := range a.zonas {
		zonas[k] = v
	}
	reservas := make(map[string]dominio.Reserva, len(a.reservas))
	for k, v := range a.reservas {
		reservas[k] = v
	}
	porClave := make(map[claveReserva]string, len(a.porClave))
	for k, v := range a.porClave {
		porClave[k] = v
	}
	outbox := append([]aplicacion.EventoReservaCreada(nil), a.outbox...)

	if err := fn(context.WithValue(ctx, claveTx{}, true)); err != nil {
		a.zonas, a.reservas, a.porClave, a.outbox = zonas, reservas, porClave, outbox
		return err
	}
	return nil
}

func (a *Almacen) ReservarCupos(ctx context.Context, zonaID string, cantidad int) (string, error) {
	defer a.bloquear(ctx)()
	z, ok := a.zonas[zonaID]
	if !ok {
		return "", dominio.ErrZonaNoEncontrada
	}
	if err := z.Reservar(cantidad); err != nil {
		return "", err
	}
	a.zonas[zonaID] = z
	return z.EventoID, nil
}

func (a *Almacen) InsertarReserva(ctx context.Context, r dominio.Reserva) error {
	defer a.bloquear(ctx)()
	k := claveReserva{r.CompradorID, r.IdempotencyKey}
	if _, existe := a.porClave[k]; existe {
		return dominio.ErrClaveDuplicada
	}
	a.reservas[r.ID] = r
	a.porClave[k] = r.ID
	return nil
}

func (a *Almacen) BuscarReservaPorClave(ctx context.Context, comprador, clave string) (dominio.Reserva, error) {
	defer a.bloquear(ctx)()
	id, ok := a.porClave[claveReserva{comprador, clave}]
	if !ok {
		return dominio.Reserva{}, dominio.ErrReservaNoEncontrada
	}
	return a.reservas[id], nil
}

func (a *Almacen) ObtenerReserva(ctx context.Context, id string) (dominio.Reserva, error) {
	defer a.bloquear(ctx)()
	r, ok := a.reservas[id]
	if !ok {
		return dominio.Reserva{}, dominio.ErrReservaNoEncontrada
	}
	return r, nil
}

func (a *Almacen) ListarZonasPorEvento(ctx context.Context, eventoID string) ([]dominio.ZonaAforo, error) {
	defer a.bloquear(ctx)()
	var out []dominio.ZonaAforo
	for _, z := range a.zonas {
		if z.EventoID == eventoID {
			out = append(out, z)
		}
	}
	return out, nil
}

// ReservaCreada agrega el evento a la outbox en memoria (dentro de la tx).
func (a *Almacen) ReservaCreada(ctx context.Context, e aplicacion.EventoReservaCreada) error {
	defer a.bloquear(ctx)()
	a.outbox = append(a.outbox, e)
	return nil
}

// --- Inspección para pruebas ---

// Zona devuelve una copia de la zona.
func (a *Almacen) Zona(id string) (dominio.ZonaAforo, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	z, ok := a.zonas[id]
	if !ok {
		return dominio.ZonaAforo{}, fmt.Errorf("zona %s no existe", id)
	}
	return z, nil
}

// TotalReservas devuelve cuántas reservas hay guardadas.
func (a *Almacen) TotalReservas() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.reservas)
}

// Eventos devuelve una copia de la outbox.
func (a *Almacen) Eventos() []aplicacion.EventoReservaCreada {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]aplicacion.EventoReservaCreada(nil), a.outbox...)
}
