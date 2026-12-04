package seguridad

import (
	"log/slog"
	"net/http"
	"slices"
	"strings"
)

type verificadorToken interface {
	Verificar(string) ([]string, error)
}

func Proteger(verificador verificadorToken, rolesPermitidos []string, siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cabeceras := r.Header.Values("Authorization")
		if len(cabeceras) != 1 {
			rechazarAutenticacion(w, r, "cabecera_ausente_o_repetida")
			return
		}

		partes := strings.Fields(cabeceras[0])
		if len(partes) != 2 || !strings.EqualFold(partes[0], "Bearer") {
			rechazarAutenticacion(w, r, "formato_bearer_invalido")
			return
		}

		roles, err := verificador.Verificar(partes[1])
		if err != nil {
			rechazarAutenticacion(w, r, motivoToken(err))
			return
		}

		for _, rol := range roles {
			if slices.Contains(rolesPermitidos, rol) {
				siguiente.ServeHTTP(w, r)
				return
			}
		}

		slog.Warn("acceso denegado", "metodo", r.Method, "ruta", r.URL.Path,
			"estado", http.StatusForbidden, "motivo", "rol_insuficiente")
		http.Error(w, "Permiso insuficiente.", http.StatusForbidden)
	})
}

func rechazarAutenticacion(w http.ResponseWriter, r *http.Request, motivo string) {
	slog.Warn("autenticación rechazada", "metodo", r.Method, "ruta", r.URL.Path,
		"estado", http.StatusUnauthorized, "motivo", motivo)
	w.Header().Set("WWW-Authenticate", "Bearer")
	http.Error(w, "Se requiere un token de acceso válido.", http.StatusUnauthorized)
}
