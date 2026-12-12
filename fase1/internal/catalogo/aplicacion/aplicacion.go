// Package aplicacion contiene los casos de uso de Catálogo y sus puertos.
//
// Las interfaces ListarEventos y ObtenerZona son el contrato que consume el
// Carril C (adaptador gRPC público y RPC interno CatalogoInterno.ObtenerZona).
package aplicacion

import (
	"context"
	"encoding/base64"
	"fmt"
	"strconv"

	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/catalogo/dominio"
)

const (
	TamanoPaginaPorDefecto = 20
	TamanoPaginaMaximo     = 100
)

// ListarEventosQuery: TamanoPagina 0 usa el valor por defecto; PaginaToken
// vacío pide la primera página.
type ListarEventosQuery struct {
	TamanoPagina int
	PaginaToken  string
}

// ListarEventosResultado: SiguientePaginaToken vacío significa que no hay más.
type ListarEventosResultado struct {
	Eventos              []dominio.Evento
	SiguientePaginaToken string
}

// ListarEventos. Errores: ErrPaginaInvalida (tamaño negativo o mayor al máximo,
// token ilegible).
type ListarEventos interface {
	Ejecutar(ctx context.Context, q ListarEventosQuery) (ListarEventosResultado, error)
}

// ObtenerZona sirve a Órdenes (por bufconn) para congelar el precio al crear la
// orden (ADR-0017). Errores: ErrZonaNoEncontrada.
type ObtenerZona interface {
	Ejecutar(ctx context.Context, zonaID string) (dominio.ZonaPrecio, error)
}

// Repositorio es el puerto de persistencia de Catálogo.
type Repositorio interface {
	// ListarEventos devuelve hasta limite eventos desde offset, en orden estable.
	ListarEventos(ctx context.Context, limite, offset int) ([]dominio.Evento, error)
	// ObtenerZona devuelve ErrZonaNoEncontrada si no existe.
	ObtenerZona(ctx context.Context, zonaID string) (dominio.ZonaPrecio, error)
}

type listarEventos struct{ repo Repositorio }

func NuevoListarEventos(repo Repositorio) ListarEventos { return &listarEventos{repo: repo} }

func (s *listarEventos) Ejecutar(ctx context.Context, q ListarEventosQuery) (ListarEventosResultado, error) {
	if q.TamanoPagina < 0 || q.TamanoPagina > TamanoPaginaMaximo {
		return ListarEventosResultado{}, fmt.Errorf("%w: tamano_pagina debe estar entre 0 y %d",
			dominio.ErrPaginaInvalida, TamanoPaginaMaximo)
	}
	tamano := q.TamanoPagina
	if tamano == 0 {
		tamano = TamanoPaginaPorDefecto
	}
	offset, err := decodificarToken(q.PaginaToken)
	if err != nil {
		return ListarEventosResultado{}, err
	}

	// Se pide uno de más para saber si hay otra página sin un COUNT aparte.
	eventos, err := s.repo.ListarEventos(ctx, tamano+1, offset)
	if err != nil {
		return ListarEventosResultado{}, err
	}
	res := ListarEventosResultado{Eventos: eventos}
	if len(eventos) > tamano {
		res.Eventos = eventos[:tamano]
		res.SiguientePaginaToken = codificarToken(offset + tamano)
	}
	return res, nil
}

type obtenerZona struct{ repo Repositorio }

func NuevoObtenerZona(repo Repositorio) ObtenerZona { return &obtenerZona{repo: repo} }

func (s *obtenerZona) Ejecutar(ctx context.Context, zonaID string) (dominio.ZonaPrecio, error) {
	if zonaID == "" {
		return dominio.ZonaPrecio{}, fmt.Errorf("%w: zona_id vacío", dominio.ErrArgumentoInvalido)
	}
	return s.repo.ObtenerZona(ctx, zonaID)
}

// El token es opaco para el cliente: el offset en base64.
func codificarToken(offset int) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.Itoa(offset)))
}

func decodificarToken(token string) (int, error) {
	if token == "" {
		return 0, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return 0, fmt.Errorf("%w: pagina_token ilegible", dominio.ErrPaginaInvalida)
	}
	n, err := strconv.Atoi(string(b))
	if err != nil || n < 0 {
		return 0, fmt.Errorf("%w: pagina_token ilegible", dominio.ErrPaginaInvalida)
	}
	return n, nil
}
