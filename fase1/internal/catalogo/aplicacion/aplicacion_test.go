package aplicacion_test

import (
	"context"
	"errors"
	"testing"

	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/catalogo/adaptadores/memoria"
	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/catalogo/aplicacion"
	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/catalogo/dominio"
)

func TestSemillaTieneDosEventosConTresZonas(t *testing.T) {
	res, err := aplicacion.NuevoListarEventos(memoria.NuevoConSemilla()).Ejecutar(context.Background(), aplicacion.ListarEventosQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Eventos) != 2 || res.SiguientePaginaToken != "" {
		t.Fatalf("eventos=%d token=%q", len(res.Eventos), res.SiguientePaginaToken)
	}
	for _, e := range res.Eventos {
		if len(e.Zonas) != 3 {
			t.Errorf("%s tiene %d zonas, quería 3", e.Nombre, len(e.Zonas))
		}
	}
}

func TestPaginacion(t *testing.T) {
	uc := aplicacion.NuevoListarEventos(memoria.NuevoConSemilla())
	p1, err := uc.Ejecutar(context.Background(), aplicacion.ListarEventosQuery{TamanoPagina: 1})
	if err != nil || len(p1.Eventos) != 1 || p1.SiguientePaginaToken == "" {
		t.Fatalf("p1=%+v err=%v", p1, err)
	}
	p2, err := uc.Ejecutar(context.Background(), aplicacion.ListarEventosQuery{TamanoPagina: 1, PaginaToken: p1.SiguientePaginaToken})
	if err != nil || len(p2.Eventos) != 1 || p2.SiguientePaginaToken != "" {
		t.Fatalf("p2=%+v err=%v", p2, err)
	}
	if p1.Eventos[0].ID == p2.Eventos[0].ID {
		t.Fatal("las páginas no deben repetir eventos")
	}
}

func TestPaginacionInvalida(t *testing.T) {
	uc := aplicacion.NuevoListarEventos(memoria.NuevoConSemilla())
	for nombre, q := range map[string]aplicacion.ListarEventosQuery{
		"tamaño negativo":   {TamanoPagina: -1},
		"tamaño enorme":     {TamanoPagina: 101},
		"token basura":      {PaginaToken: "%%%"},
		"token no numérico": {PaginaToken: "YWJj"}, // "abc"
	} {
		t.Run(nombre, func(t *testing.T) {
			if _, err := uc.Ejecutar(context.Background(), q); !errors.Is(err, dominio.ErrPaginaInvalida) {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

func TestObtenerZona(t *testing.T) {
	uc := aplicacion.NuevoObtenerZona(memoria.NuevoConSemilla())
	z, err := uc.Ejecutar(context.Background(), memoria.Evento1VIP)
	if err != nil || z.Precio.Centavos != 45000 || z.Precio.Moneda != "GTQ" || z.EventoID != memoria.Evento1 {
		t.Fatalf("z=%+v err=%v", z, err)
	}
	if _, err := uc.Ejecutar(context.Background(), "no-existe"); !errors.Is(err, dominio.ErrZonaNoEncontrada) {
		t.Fatalf("err = %v", err)
	}
	if _, err := uc.Ejecutar(context.Background(), ""); !errors.Is(err, dominio.ErrArgumentoInvalido) {
		t.Fatalf("err = %v", err)
	}
}
