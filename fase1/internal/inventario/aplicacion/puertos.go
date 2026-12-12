package aplicacion

import (
	"context"
	"time"

	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/inventario/dominio"
)

// Repositorio es el puerto de persistencia de Inventario. Lo implementa
// adaptadores/postgres (y adaptadores/memoria para pruebas).
//
// Dentro de EjecutorTx.EnTransaccion, todos los métodos usan la transacción
// que viaja en el ctx (convención de compartido/tx, a cerrar en G0).
type Repositorio interface {
	// ReservarCupos aplica de forma ATÓMICA la regla de aforo y devuelve el
	// evento al que pertenece la zona. En Postgres es un único UPDATE
	// condicional con RETURNING (ADR-0006); si afecta 0 filas, distingue
	// ErrZonaNoEncontrada de ErrAforoAgotado.
	ReservarCupos(ctx context.Context, zonaID string, cantidad int) (eventoID string, err error)

	// InsertarReserva guarda la reserva. Devuelve ErrClaveDuplicada si el
	// comprador ya usó esa idempotency_key.
	InsertarReserva(ctx context.Context, r dominio.Reserva) error

	// BuscarReservaPorClave devuelve ErrReservaNoEncontrada si no existe.
	BuscarReservaPorClave(ctx context.Context, compradorID, idempotencyKey string) (dominio.Reserva, error)

	// ObtenerReserva devuelve ErrReservaNoEncontrada si no existe.
	ObtenerReserva(ctx context.Context, reservaID string) (dominio.Reserva, error)

	// ListarZonasPorEvento devuelve las zonas con su aforo actual.
	ListarZonasPorEvento(ctx context.Context, eventoID string) ([]dominio.ZonaAforo, error)
}

// EjecutorTx corre fn dentro de una transacción: confirma si fn devuelve nil y
// deshace todo si devuelve error. Debe alinearse con compartido/tx (Carril A)
// en el gate G0.
type EjecutorTx interface {
	EnTransaccion(ctx context.Context, fn func(ctx context.Context) error) error
}

// EventoReservaCreada es lo que Inventario quiere publicar. Es un tipo propio
// del módulo: el adaptador de outbox lo traduce al esquema Avro
// ReservaCreada, así el módulo no depende de los structs compartidos.
type EventoReservaCreada struct {
	ReservaID   string
	ZonaID      string
	EventoID    string // catalogo_evento_id en Avro
	CompradorID string
	Cantidad    int
	ExpiraEn    time.Time
}

// PublicadorEventos solo inserta en la outbox DENTRO de la transacción en
// curso. Nunca publica directo a Kafka (ADR-0009). El correlation_id lo toma
// la implementación desde el ctx.
type PublicadorEventos interface {
	ReservaCreada(ctx context.Context, e EventoReservaCreada) error
}

// Reloj permite probar el vencimiento sin dormir.
type Reloj interface{ Ahora() time.Time }

// GeneradorID crea UUID v4 en texto.
type GeneradorID interface{ Nuevo() string }
