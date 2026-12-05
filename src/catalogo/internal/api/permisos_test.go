package api

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NelsonCun/GRUPO18_SOFTWARE_AVANZADO/catalogo/internal/eventos"
)

func TestPermisosPorRolYEndpoint(t *testing.T) {
	roles := []string{"comprador", "organizador", "administrador"}

	// Los códigos corresponden al orden de los tres roles anteriores.
	operaciones := []struct {
		metodo  string
		ruta    string
		cuerpo  string
		codigos [3]int
	}{
		{"GET", "/eventos", "", [3]int{200, 200, 200}},
		{"GET", "/eventos/{id}", "", [3]int{200, 200, 200}},
		{"POST", "/eventos", `{"nombre":"Festival","fecha":"2026-12-06"}`, [3]int{403, 201, 201}},
		{"POST", "/eventos/{id}/cancelar", "", [3]int{403, 403, 200}},
	}

	for _, op := range operaciones {
		for i, rol := range roles {
			t.Run(rol+" "+op.metodo+" "+op.ruta, func(t *testing.T) {
				var almacen eventos.Almacen
				inicial, err := almacen.Crear(eventos.CrearEventoSolicitud{
					Nombre: "Concierto USAC",
					Fecha:  "2026-12-05",
				})
				if err != nil {
					t.Fatal(err)
				}

				verificador := verificarEnPrueba(func(_ string) ([]string, error) {
					return []string{rol}, nil
				})
				rutas := NuevasRutas(&almacen, verificador)

				ruta := strings.ReplaceAll(op.ruta, "{id}", inicial.ID)
				solicitud := httptest.NewRequest(op.metodo, ruta, strings.NewReader(op.cuerpo))
				solicitud.Header.Set("Authorization", "Bearer prueba-matriz")
				if op.cuerpo != "" {
					solicitud.Header.Set("Content-Type", "application/json")
				}

				respuesta := httptest.NewRecorder()
				rutas.ServeHTTP(respuesta, solicitud)

				esperado := op.codigos[i]
				if respuesta.Code != esperado {
					t.Fatalf("se esperaba %d, se obtuvo %d: %s",
						esperado, respuesta.Code, respuesta.Body.String())
				}
				if esperado == 403 {
					lista := almacen.Listar()
					if len(lista) != 1 || lista[0] != inicial {
						t.Fatalf("la operación denegada modificó el catálogo: %+v", lista)
					}
				}
			})
		}
	}
}
