package api

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/NelsonCun/GRUPO18_SOFTWARE_AVANZADO/catalogo/internal/eventos"
)

func crearEvento(almacen *eventos.Almacen) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		decodificador := json.NewDecoder(r.Body)

		var campos map[string]string
		if err := decodificador.Decode(&campos); err != nil {
			http.Error(w, "Se esperaba un objeto JSON con nombre y fecha.", http.StatusBadRequest)
			return
		}

		var adicional json.RawMessage
		if err := decodificador.Decode(&adicional); err != io.EOF {
			http.Error(w, "El cuerpo debe contener un único objeto JSON.", http.StatusBadRequest)
			return
		}

		nombre, tieneNombre := campos["nombre"]
		fecha, tieneFecha := campos["fecha"]
		if len(campos) != 2 || !tieneNombre || !tieneFecha {
			http.Error(w, "Los campos admitidos y obligatorios son nombre y fecha.", http.StatusBadRequest)
			return
		}

		creado, err := almacen.Crear(eventos.CrearEventoSolicitud{
			Nombre: nombre,
			Fecha:  fecha,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(creado)
	}
}
