package eventos

import (
	"errors"
	"strconv"
	"sync"
	"time"
)

type Almacen struct {
	mu      sync.RWMutex
	eventos []Evento
}

func (a *Almacen) Crear(solicitud CrearEventoSolicitud) (Evento, error) {
	if solicitud.Nombre == "" {
		return Evento{}, errors.New("el nombre es obligatorio")
	}

	if _, err := time.Parse(time.DateOnly, solicitud.Fecha); err != nil {
		return Evento{}, errors.New("la fecha debe ser válida y usar el formato YYYY-MM-DD")
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	evento := Evento{
		ID:     "evt-" + strconv.Itoa(len(a.eventos)+1),
		Nombre: solicitud.Nombre,
		Fecha:  solicitud.Fecha,
		Estado: "activo",
	}

	a.eventos = append(a.eventos, evento)
	return evento, nil
}

func (a *Almacen) Listar() []Evento {
	a.mu.RLock()
	defer a.mu.RUnlock()

	lista := make([]Evento, len(a.eventos))
	copy(lista, a.eventos)
	return lista
}

func (a *Almacen) Obtener(id string) (Evento, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	for _, evento := range a.eventos {
		if evento.ID == id {
			return evento, true
		}
	}
	return Evento{}, false
}

func (a *Almacen) Cancelar(id string) (Evento, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()

	for i := range a.eventos {
		if a.eventos[i].ID == id {
			a.eventos[i].Estado = "cancelado"
			return a.eventos[i], true
		}
	}
	return Evento{}, false
}
