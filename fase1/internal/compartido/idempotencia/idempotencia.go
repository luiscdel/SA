// Package idempotencia implementa el middleware de idempotencia en dos capas
// (Redis rápido + PostgreSQL como garantía) del ADR-0010/ADR-0023.
package idempotencia

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/compartido/consumidor"
	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/compartido/tx"
)

// Cache es la capa rápida de idempotencia. Puede ser nil.
type Cache interface {
	Existe(ctx context.Context, clave string) (bool, error)
	Marcar(ctx context.Context, clave string, ttl time.Duration) error
}

// Config construye el middleware para un consumidor y un esquema.
type Config struct {
	Gestor     *tx.GestorPostgres
	Esquema    string
	Consumidor string
	Cache      Cache
	TTL        time.Duration
	Logger     *slog.Logger
}

// Middleware envuelve manejadores y evita ejecutar dos veces el mismo evento.
type Middleware struct {
	gestor     *tx.GestorPostgres
	esquema    string
	consumidor string
	cache      Cache
	ttl        time.Duration
	log        *slog.Logger
	tabla      string
}

// Nuevo valida la configuración del middleware.
func Nuevo(cfg Config) (*Middleware, error) {
	if cfg.Gestor == nil {
		return nil, errors.New("el middleware de idempotencia necesita un gestor de transacciones")
	}
	if strings.TrimSpace(cfg.Esquema) == "" {
		return nil, errors.New("el middleware de idempotencia necesita un esquema")
	}
	if strings.TrimSpace(cfg.Consumidor) == "" {
		return nil, errors.New("el middleware de idempotencia necesita un consumidor")
	}

	ttl := cfg.TTL
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}

	return &Middleware{
		gestor:     cfg.Gestor,
		esquema:    cfg.Esquema,
		consumidor: cfg.Consumidor,
		cache:      cfg.Cache,
		ttl:        ttl,
		log:        logger,
		tabla:      pgx.Identifier{cfg.Esquema, "eventos_procesados"}.Sanitize(),
	}, nil
}

// Envolver devuelve el manejador protegido por las dos capas.
func (m *Middleware) Envolver(manejador consumidor.Manejador) consumidor.Manejador {
	return func(ctx context.Context, mensaje consumidor.Mensaje) error {
		clave := m.clave(mensaje.EventoID.String())

		if m.cache != nil {
			existe, err := m.cache.Existe(ctx, clave)
			if err != nil {
				m.log.Warn("no se pudo consultar Redis; se usa PostgreSQL",
					"consumidor", m.consumidor, "evento_id", mensaje.EventoID, "err", err)
			} else if existe {
				m.log.Debug("evento duplicado en Redis, se omite",
					"consumidor", m.consumidor, "evento_id", mensaje.EventoID)
				return nil
			}
		}

		if err := m.procesarEnTransaccion(ctx, mensaje, manejador); err != nil {
			return err
		}

		if m.cache != nil {
			if err := m.cache.Marcar(ctx, clave, m.ttl); err != nil {
				m.log.Warn("no se pudo marcar el evento en Redis",
					"consumidor", m.consumidor, "evento_id", mensaje.EventoID, "err", err)
			}
		}
		return nil
	}
}

func (m *Middleware) procesarEnTransaccion(
	ctx context.Context,
	mensaje consumidor.Mensaje,
	manejador consumidor.Manejador,
) error {
	insertar := fmt.Sprintf(`
		INSERT INTO %s (consumidor, evento_id)
		VALUES ($1, $2)
		ON CONFLICT DO NOTHING`, m.tabla)

	return m.gestor.EnTransaccion(ctx, func(ctx context.Context) error {
		ejecutor := m.gestor.Ejecutor(ctx)
		etiqueta, err := ejecutor.Exec(ctx, insertar, m.consumidor, mensaje.EventoID.String())
		if err != nil {
			return fmt.Errorf("registrar evento procesado: %w", err)
		}
		if etiqueta.RowsAffected() == 0 {
			m.log.Debug("evento duplicado en PostgreSQL, se omite",
				"consumidor", m.consumidor, "evento_id", mensaje.EventoID)
			return nil
		}
		return manejador(ctx, mensaje)
	})
}

func (m *Middleware) clave(eventoID string) string {
	return "evento:" + m.consumidor + ":" + eventoID
}
