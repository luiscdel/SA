package api

import (
	"encoding/json"
	"net/http"

	"github.com/NelsonCun/GRUPO18_SOFTWARE_AVANZADO/catalogo/internal/eventos"
	"github.com/NelsonCun/GRUPO18_SOFTWARE_AVANZADO/catalogo/internal/seguridad"
)

type verificadorAcceso interface {
	Verificar(string) ([]string, error)
}

func NuevasRutas(almacen *eventos.Almacen, verificador verificadorAcceso) http.Handler {
	mux := http.NewServeMux()

	lectura := []string{"comprador", "organizador", "administrador"}
	permisos := map[string][]string{
		"GET /eventos":                lectura,
		"GET /eventos/{id}":           lectura,
		"POST /eventos":               {"organizador", "administrador"},
		"POST /eventos/{id}/cancelar": {"administrador"},
	}

	registrar := func(patron string, handler http.HandlerFunc) {
		roles, existe := permisos[patron]
		if !existe {
			panic("falta la política de permisos para " + patron)
		}
		mux.Handle(patron, seguridad.Proteger(verificador, roles, handler))
	}

	registrar("GET /eventos", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(almacen.Listar())
	})

	registrar("POST /eventos", crearEvento(almacen))

	registrar("GET /eventos/{id}", func(w http.ResponseWriter, r *http.Request) {
		evento, encontrado := almacen.Obtener(r.PathValue("id"))
		responderEvento(w, evento, encontrado)
	})

	registrar("POST /eventos/{id}/cancelar", func(w http.ResponseWriter, r *http.Request) {
		evento, encontrado := almacen.Cancelar(r.PathValue("id"))
		responderEvento(w, evento, encontrado)
	})

	return mux
}

func responderEvento(w http.ResponseWriter, evento eventos.Evento, encontrado bool) {
	if !encontrado {
		http.Error(w, "No existe un evento con el ID proporcionado.", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(evento)
}
