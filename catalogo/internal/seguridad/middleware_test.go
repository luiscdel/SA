package seguridad

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

type verificarFunc func(string) ([]string, error)

func (f verificarFunc) Verificar(token string) ([]string, error) {
	return f(token)
}

func TestProtegerOperacion(t *testing.T) {
	casos := []struct {
		nombre       string
		autorizacion string
		roles        []string
		err          error
		estado       int
	}{
		{nombre: "sin token", estado: 401},
		{nombre: "esquema incorrecto", autorizacion: "Basic ejemplo", estado: 401},
		{nombre: "audiencia incorrecta", autorizacion: "Bearer ejemplo",
			err: jwt.ErrTokenInvalidAudience, estado: 401},
		{nombre: "token vencido", autorizacion: "Bearer ejemplo",
			err: jwt.ErrTokenExpired, estado: 401},
		{nombre: "comprador intenta crear", autorizacion: "Bearer ejemplo",
			roles: []string{"comprador"}, estado: 403},
		{nombre: "organizador puede crear", autorizacion: "Bearer ejemplo",
			roles: []string{"comprador", "organizador"}, estado: 201},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			verificador := verificarFunc(func(token string) ([]string, error) {
				if token != "ejemplo" {
					t.Fatalf("token entregado al verificador: %q", token)
				}
				return caso.roles, caso.err
			})

			ejecutado := false
			crear := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				ejecutado = true
				w.WriteHeader(http.StatusCreated)
			})

			handler := Proteger(verificador, []string{"organizador", "administrador"}, crear)
			solicitud := httptest.NewRequest(http.MethodPost, "/eventos", nil)
			if caso.autorizacion != "" {
				solicitud.Header.Set("Authorization", caso.autorizacion)
			}
			respuesta := httptest.NewRecorder()
			handler.ServeHTTP(respuesta, solicitud)

			if respuesta.Code != caso.estado {
				t.Fatalf("se esperaba %d, se obtuvo %d", caso.estado, respuesta.Code)
			}
			if caso.estado == 401 && respuesta.Result().Header.Get("WWW-Authenticate") != "Bearer" {
				t.Fatal("falta WWW-Authenticate: Bearer en la respuesta 401")
			}
			if ejecutado != (caso.estado == 201) {
				t.Fatalf("ejecución inesperada del handler: %t", ejecutado)
			}
		})
	}
}
