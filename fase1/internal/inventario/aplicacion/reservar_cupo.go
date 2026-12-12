package aplicacion

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/inventario/dominio"
)

const maxLongitudClave = 128

// Config agrupa las reglas ajustables (TICKETERA_RESERVA_TTL y
// TICKETERA_MAX_CUPOS_POR_RESERVA).
type Config struct {
	TTL                time.Duration // 10 min por defecto; 20 s en pruebas (ADR-0007)
	MaxCuposPorReserva int           // propuesta: 6
}

type reservarCupo struct {
	repo   Repositorio
	tx     EjecutorTx
	pub    PublicadorEventos
	reloj  Reloj
	ids    GeneradorID
	config Config
}

// NuevoReservarCupo arma el caso de uso con sus puertos.
func NuevoReservarCupo(repo Repositorio, tx EjecutorTx, pub PublicadorEventos,
	reloj Reloj, ids GeneradorID, cfg Config) ReservarCupo {
	return &reservarCupo{repo: repo, tx: tx, pub: pub, reloj: reloj, ids: ids, config: cfg}
}

func (s *reservarCupo) Ejecutar(ctx context.Context, cmd ReservarCupoCmd) (dominio.Reserva, error) {
	if err := s.validar(cmd); err != nil {
		return dominio.Reserva{}, err
	}

	// Camino rápido del reintento: si la clave ya existe se devuelve la reserva
	// original y no se toca la fila caliente de la zona.
	r, err := s.repo.BuscarReservaPorClave(ctx, cmd.CompradorID, cmd.IdempotencyKey)
	if err == nil {
		return r, nil
	}
	if !errors.Is(err, dominio.ErrReservaNoEncontrada) {
		return dominio.Reserva{}, err
	}

	var creada dominio.Reserva
	err = s.tx.EnTransaccion(ctx, func(ctx context.Context) error {
		// 1) Regla de aforo atómica. Nunca se lee el contador para decidir aquí.
		eventoID, err := s.repo.ReservarCupos(ctx, cmd.ZonaID, cmd.Cantidad)
		if err != nil {
			return err
		}
		nueva, err := dominio.NuevaReserva(s.ids.Nuevo(), cmd.ZonaID, eventoID, cmd.CompradorID,
			cmd.Cantidad, cmd.IdempotencyKey, s.reloj.Ahora(), s.config.TTL)
		if err != nil {
			return err
		}
		// 2) Reserva y evento en la MISMA transacción que el cambio de aforo.
		if err := s.repo.InsertarReserva(ctx, nueva); err != nil {
			return err
		}
		if err := s.pub.ReservaCreada(ctx, EventoReservaCreada{
			ReservaID:   nueva.ID,
			ZonaID:      nueva.ZonaID,
			EventoID:    nueva.EventoID,
			CompradorID: nueva.CompradorID,
			Cantidad:    nueva.Cantidad,
			ExpiraEn:    nueva.ExpiraEn,
		}); err != nil {
			return err
		}
		creada = nueva
		return nil
	})
	if errors.Is(err, dominio.ErrClaveDuplicada) {
		// Dos reintentos simultáneos con la misma clave: el otro ganó. Esta
		// transacción hizo rollback completo (el aforo no se descontó dos
		// veces); se devuelve la reserva del ganador.
		return s.repo.BuscarReservaPorClave(ctx, cmd.CompradorID, cmd.IdempotencyKey)
	}
	if err != nil {
		return dominio.Reserva{}, err
	}
	return creada, nil
}

func (s *reservarCupo) validar(cmd ReservarCupoCmd) error {
	switch {
	case cmd.CompradorID == "":
		return fmt.Errorf("%w: comprador vacío", dominio.ErrArgumentoInvalido)
	case cmd.ZonaID == "":
		return fmt.Errorf("%w: zona_id vacío", dominio.ErrArgumentoInvalido)
	case cmd.IdempotencyKey == "" || len(cmd.IdempotencyKey) > maxLongitudClave:
		return fmt.Errorf("%w: idempotency_key debe tener entre 1 y %d caracteres",
			dominio.ErrArgumentoInvalido, maxLongitudClave)
	case cmd.Cantidad < 1 || cmd.Cantidad > s.config.MaxCuposPorReserva:
		return fmt.Errorf("%w: cantidad debe estar entre 1 y %d",
			dominio.ErrCantidadInvalida, s.config.MaxCuposPorReserva)
	}
	return nil
}
