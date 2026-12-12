// Package logger construye los logs JSON del monolito y enriquece el logger
// con los identificadores que viajan en el contexto.
package logger

import (
	"context"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/compartido/correlacion"
)

type claveContexto string

const (
	claveOrdenID   claveContexto = "orden_id"
	claveReservaID claveContexto = "reserva_id"
)

// ConOrdenID guarda el id de la orden en el contexto para los logs.
func ConOrdenID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, claveOrdenID, id)
}

// ConReservaID guarda el id de la reserva en el contexto para los logs.
func ConReservaID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, claveReservaID, id)
}

// OrdenID devuelve el id de la orden guardado en el contexto, si existe.
func OrdenID(ctx context.Context) string {
	id, _ := ctx.Value(claveOrdenID).(string)
	return id
}

// ReservaID devuelve el id de la reserva guardado en el contexto, si existe.
func ReservaID(ctx context.Context) string {
	id, _ := ctx.Value(claveReservaID).(string)
	return id
}

// Nuevo crea un logger JSON que escribe en stdout.
func Nuevo(nivel, modulo string) *slog.Logger {
	return NuevoConSalida(os.Stdout, nivel, modulo)
}

// NuevoConSalida crea un logger JSON que escribe en salida.
func NuevoConSalida(salida io.Writer, nivel, modulo string) *slog.Logger {
	handler := slog.NewJSONHandler(salida, &slog.HandlerOptions{
		Level:       nivelSlog(nivel),
		ReplaceAttr: clavesEnEspanol,
	})
	return slog.New(handler).With("modulo", modulo)
}

// DesdeContexto devuelve un logger con correlation_id y, si existen, orden_id
// y reserva_id. Así el caso de uso no tiene que pasarlos a mano.
func DesdeContexto(ctx context.Context, base *slog.Logger) *slog.Logger {
	l := base
	if id := correlacion.De(ctx); id != "" {
		l = l.With("correlation_id", id)
	}
	if id := OrdenID(ctx); id != "" {
		l = l.With("orden_id", id)
	}
	if id := ReservaID(ctx); id != "" {
		l = l.With("reserva_id", id)
	}
	return l
}

func nivelSlog(nivel string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(nivel)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func clavesEnEspanol(grupos []string, a slog.Attr) slog.Attr {
	if len(grupos) > 0 {
		return a
	}
	switch a.Key {
	case slog.TimeKey:
		a.Key = "ts"
	case slog.LevelKey:
		a.Key = "nivel"
	case slog.MessageKey:
		a.Key = "mensaje"
	}
	return a
}
