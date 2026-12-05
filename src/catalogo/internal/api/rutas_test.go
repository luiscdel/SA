package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NelsonCun/GRUPO18_SOFTWARE_AVANZADO/catalogo/internal/eventos"
)

func TestListarEventosHTTP(t *testing.T) {
	var almacen eventos.Almacen
	rutas := rutasParaPruebaFuncional(&almacen)

	t.Run("catalogo vacio", func(t *testing.T) {
		solicitud := httptest.NewRequest(http.MethodGet, "/eventos", nil)
		respuesta := httptest.NewRecorder()

		rutas.ServeHTTP(respuesta, solicitud)

		if respuesta.Code != http.StatusOK {
			t.Fatalf("se esperaba 200, se obtuvo %d", respuesta.Code)
		}
		if tipo := respuesta.Result().Header.Get("Content-Type"); tipo != "application/json" {
			t.Fatalf("Content-Type inesperado: %q", tipo)
		}
		if cuerpo := strings.TrimSpace(respuesta.Body.String()); cuerpo != "[]" {
			t.Fatalf("se esperaba [], se obtuvo %q", cuerpo)
		}
	})

	t.Run("catalogo con un evento", func(t *testing.T) {
		creado, err := almacen.Crear(eventos.CrearEventoSolicitud{
			Nombre: "Concierto USAC",
			Fecha:  "2026-12-05",
		})
		if err != nil {
			t.Fatal(err)
		}

		solicitud := httptest.NewRequest(http.MethodGet, "/eventos", nil)
		respuesta := httptest.NewRecorder()
		rutas.ServeHTTP(respuesta, solicitud)

		if respuesta.Code != http.StatusOK {
			t.Fatalf("se esperaba 200, se obtuvo %d", respuesta.Code)
		}

		var lista []eventos.Evento
		if err := json.Unmarshal(respuesta.Body.Bytes(), &lista); err != nil {
			t.Fatalf("el cuerpo no es un arreglo JSON de eventos: %v", err)
		}
		if len(lista) != 1 || lista[0] != creado {
			t.Fatalf("el listado no coincide con el evento creado: %+v", lista)
		}
	})
}

func TestCrearEventoHTTP(t *testing.T) {
	var almacen eventos.Almacen
	rutas := rutasParaPruebaFuncional(&almacen)

	cuerpo := `{"nombre":"Concierto USAC","fecha":"2026-12-05"}`
	solicitud := httptest.NewRequest(http.MethodPost, "/eventos", strings.NewReader(cuerpo))
	solicitud.Header.Set("Content-Type", "application/json")
	respuesta := httptest.NewRecorder()

	rutas.ServeHTTP(respuesta, solicitud)

	if respuesta.Code != http.StatusCreated {
		t.Fatalf("se esperaba 201, se obtuvo %d: %s", respuesta.Code, respuesta.Body.String())
	}
	if tipo := respuesta.Result().Header.Get("Content-Type"); tipo != "application/json" {
		t.Fatalf("Content-Type inesperado: %q", tipo)
	}

	var creado eventos.Evento
	if err := json.Unmarshal(respuesta.Body.Bytes(), &creado); err != nil {
		t.Fatalf("respuesta JSON inválida: %v", err)
	}
	if creado.ID == "" || creado.Estado != "activo" ||
		creado.Nombre != "Concierto USAC" || creado.Fecha != "2026-12-05" {
		t.Fatalf("evento devuelto inesperado: %+v", creado)
	}

	guardado, encontrado := almacen.Obtener(creado.ID)
	if !encontrado || guardado != creado {
		t.Fatalf("la respuesta no coincide con el evento almacenado: %+v", guardado)
	}
}

func TestCrearEventoHTTPRechazaCuerpoInvalido(t *testing.T) {
	casos := map[string]string{
		"cuerpo vacío":       ``,
		"JSON incompleto":    `{"nombre":`,
		"falta fecha":        `{"nombre":"Festival"}`,
		"fecha inexistente":  `{"nombre":"Festival","fecha":"2026-02-30"}`,
		"estado del cliente": `{"nombre":"Festival","fecha":"2026-12-05","estado":"cancelado"}`,
		"clave incorrecta":   `{"Nombre":"Festival","fecha":"2026-12-05"}`,
		"dos objetos":        `{"nombre":"Festival","fecha":"2026-12-05"} {}`,
	}

	for nombre, cuerpo := range casos {
		t.Run(nombre, func(t *testing.T) {
			var almacen eventos.Almacen
			solicitud := httptest.NewRequest(http.MethodPost, "/eventos", strings.NewReader(cuerpo))
			solicitud.Header.Set("Content-Type", "application/json")
			respuesta := httptest.NewRecorder()

			rutasParaPruebaFuncional(&almacen).ServeHTTP(respuesta, solicitud)

			if respuesta.Code != http.StatusBadRequest {
				t.Fatalf("se esperaba 400, se obtuvo %d", respuesta.Code)
			}
			if len(almacen.Listar()) != 0 {
				t.Fatal("la solicitud inválida modificó el catálogo")
			}
		})
	}
}

func TestConsultarYCancelarEventoHTTP(t *testing.T) {
	var almacen eventos.Almacen
	rutas := rutasParaPruebaFuncional(&almacen)

	primero, err := almacen.Crear(eventos.CrearEventoSolicitud{
		Nombre: "Concierto USAC",
		Fecha:  "2026-12-05",
	})
	if err != nil {
		t.Fatal(err)
	}

	segundo, err := almacen.Crear(eventos.CrearEventoSolicitud{
		Nombre: "Festival",
		Fecha:  "2026-12-06",
	})
	if err != nil {
		t.Fatal(err)
	}

	ruta := "/eventos/" + segundo.ID
	cancelado := segundo
	cancelado.Estado = "cancelado"

	pasos := []struct {
		metodo   string
		ruta     string
		esperado eventos.Evento
	}{
		{http.MethodGet, ruta, segundo},
		{http.MethodPost, ruta + "/cancelar", cancelado},
		{http.MethodPost, ruta + "/cancelar", cancelado},
		{http.MethodGet, ruta, cancelado},
	}

	for _, paso := range pasos {
		solicitud := httptest.NewRequest(paso.metodo, paso.ruta, nil)
		respuesta := httptest.NewRecorder()
		rutas.ServeHTTP(respuesta, solicitud)

		if respuesta.Code != http.StatusOK {
			t.Fatalf("%s %s: se esperaba 200, se obtuvo %d",
				paso.metodo, paso.ruta, respuesta.Code)
		}
		if tipo := respuesta.Result().Header.Get("Content-Type"); tipo != "application/json" {
			t.Fatalf("%s %s: Content-Type inesperado: %q", paso.metodo, paso.ruta, tipo)
		}

		var recibido eventos.Evento
		if err := json.Unmarshal(respuesta.Body.Bytes(), &recibido); err != nil {
			t.Fatalf("%s %s: respuesta JSON inválida: %v", paso.metodo, paso.ruta, err)
		}
		if recibido != paso.esperado {
			t.Fatalf("%s %s: se esperaba %+v, se obtuvo %+v",
				paso.metodo, paso.ruta, paso.esperado, recibido)
		}
	}

	intacto, encontrado := almacen.Obtener(primero.ID)
	if !encontrado || intacto != primero {
		t.Fatalf("la operación sobre el segundo evento alteró el primero: %+v", intacto)
	}
}

func TestEventoInexistenteHTTP(t *testing.T) {
	var almacen eventos.Almacen
	rutas := rutasParaPruebaFuncional(&almacen)

	for _, caso := range []struct{ metodo, ruta string }{
		{http.MethodGet, "/eventos/inexistente"},
		{http.MethodPost, "/eventos/inexistente/cancelar"},
	} {
		solicitud := httptest.NewRequest(caso.metodo, caso.ruta, nil)
		respuesta := httptest.NewRecorder()
		rutas.ServeHTTP(respuesta, solicitud)

		if respuesta.Code != http.StatusNotFound {
			t.Errorf("%s %s: se esperaba 404, se obtuvo %d",
				caso.metodo, caso.ruta, respuesta.Code)
		}
	}
}

type verificarEnPrueba func(string) ([]string, error)

func (f verificarEnPrueba) Verificar(token string) ([]string, error) {
	return f(token)
}

func rutasParaPruebaFuncional(almacen *eventos.Almacen) http.Handler {
	verificador := verificarEnPrueba(func(_ string) ([]string, error) {
		return []string{"administrador"}, nil
	})
	rutas := NuevasRutas(almacen, verificador)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("Authorization", "Bearer prueba-funcional")
		rutas.ServeHTTP(w, r)
	})
}
