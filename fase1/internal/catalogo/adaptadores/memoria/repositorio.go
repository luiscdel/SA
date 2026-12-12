// Package memoria es un repositorio de Catálogo en memoria con la misma semilla
// que migrations/catalogo/00002_semilla.sql (mismos UUID). Sirve para pruebas
// y para levantar el sistema sin Postgres.
package memoria

import (
	"context"
	"time"

	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/catalogo/aplicacion"
	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/catalogo/dominio"
)

// UUID de la semilla. DEBEN coincidir con las migraciones de catalogo e
// inventario; las pruebas de carga y e2e dependen de ellos.
const (
	Evento1 = "a0000000-0000-4000-8000-000000000001" // Festival Sol de Invierno
	Evento2 = "a0000000-0000-4000-8000-000000000002" // Festival Luna Nueva

	Evento1General = "b0000000-0000-4000-8000-000000000011"
	Evento1VIP     = "b0000000-0000-4000-8000-000000000012"
	Evento1Cupo1   = "b0000000-0000-4000-8000-000000000013" // capacidad 1: pruebas de concurrencia

	Evento2General = "b0000000-0000-4000-8000-000000000021"
	Evento2VIP     = "b0000000-0000-4000-8000-000000000022"
	Evento2Cupo1   = "b0000000-0000-4000-8000-000000000023" // capacidad 1
)

var _ aplicacion.Repositorio = (*Repositorio)(nil)

// Repositorio guarda los eventos en una lista inmutable.
type Repositorio struct {
	eventos []dominio.Evento
}

// NuevoConSemilla devuelve un repositorio con 2 eventos y 3 zonas cada uno.
func NuevoConSemilla() *Repositorio { return &Repositorio{eventos: semilla()} }

func (r *Repositorio) ListarEventos(_ context.Context, limite, offset int) ([]dominio.Evento, error) {
	if offset >= len(r.eventos) {
		return nil, nil
	}
	fin := offset + limite
	if fin > len(r.eventos) {
		fin = len(r.eventos)
	}
	return append([]dominio.Evento(nil), r.eventos[offset:fin]...), nil
}

func (r *Repositorio) ObtenerZona(_ context.Context, zonaID string) (dominio.ZonaPrecio, error) {
	for _, e := range r.eventos {
		for _, z := range e.Zonas {
			if z.ID == zonaID {
				return z, nil
			}
		}
	}
	return dominio.ZonaPrecio{}, dominio.ErrZonaNoEncontrada
}

func semilla() []dominio.Evento {
	q := func(centavos int64) dominio.Monto { return dominio.Monto{Centavos: centavos, Moneda: "GTQ"} }
	dia := func(d int) dominio.Fecha {
		ini := time.Date(2027, 2, d, 16, 0, 0, 0, time.UTC)
		return dominio.Fecha{Inicio: ini, Fin: ini.Add(8 * time.Hour)}
	}
	return []dominio.Evento{
		{
			ID: Evento1, Nombre: "Festival Sol de Invierno",
			Lugar:  dominio.Lugar{ID: "c0000000-0000-4000-8000-000000000001", Nombre: "Parque de la Industria", Ciudad: "Guatemala"},
			Fechas: []dominio.Fecha{dia(12), dia(13)},
			Zonas: []dominio.ZonaPrecio{
				{ID: Evento1General, EventoID: Evento1, Nombre: "General", Precio: q(15000)},
				{ID: Evento1VIP, EventoID: Evento1, Nombre: "VIP", Precio: q(45000)},
				{ID: Evento1Cupo1, EventoID: Evento1, Nombre: "Palco único", Precio: q(90000)},
			},
		},
		{
			ID: Evento2, Nombre: "Festival Luna Nueva",
			Lugar:  dominio.Lugar{ID: "c0000000-0000-4000-8000-000000000002", Nombre: "Anfiteatro de Antigua", Ciudad: "Antigua Guatemala"},
			Fechas: []dominio.Fecha{dia(20)},
			Zonas: []dominio.ZonaPrecio{
				{ID: Evento2General, EventoID: Evento2, Nombre: "General", Precio: q(12000)},
				{ID: Evento2VIP, EventoID: Evento2, Nombre: "VIP", Precio: q(38000)},
				{ID: Evento2Cupo1, EventoID: Evento2, Nombre: "Palco único", Precio: q(75000)},
			},
		},
	}
}
