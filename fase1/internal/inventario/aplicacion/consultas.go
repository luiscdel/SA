package aplicacion

import (
	"context"
	"fmt"

	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/inventario/dominio"
)

type obtenerDisponibilidad struct{ repo Repositorio }

// NuevoObtenerDisponibilidad arma la consulta de aforo por evento.
func NuevoObtenerDisponibilidad(repo Repositorio) ObtenerDisponibilidad {
	return &obtenerDisponibilidad{repo: repo}
}

func (s *obtenerDisponibilidad) Ejecutar(ctx context.Context, eventoID string) ([]dominio.ZonaAforo, error) {
	if eventoID == "" {
		return nil, fmt.Errorf("%w: evento_id vacío", dominio.ErrArgumentoInvalido)
	}
	zonas, err := s.repo.ListarZonasPorEvento(ctx, eventoID)
	if err != nil {
		return nil, err
	}
	if len(zonas) == 0 {
		return nil, dominio.ErrEventoNoEncontrado
	}
	return zonas, nil
}

type obtenerReserva struct{ repo Repositorio }

// NuevoObtenerReserva arma la consulta interna que usa Órdenes.
func NuevoObtenerReserva(repo Repositorio) ObtenerReserva { return &obtenerReserva{repo: repo} }

func (s *obtenerReserva) Ejecutar(ctx context.Context, reservaID string) (dominio.Reserva, error) {
	if reservaID == "" {
		return dominio.Reserva{}, fmt.Errorf("%w: reserva_id vacío", dominio.ErrArgumentoInvalido)
	}
	return s.repo.ObtenerReserva(ctx, reservaID)
}
