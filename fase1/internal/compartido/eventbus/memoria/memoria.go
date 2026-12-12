// Package memoria implementa un bus de eventos en memoria para pruebas.
//
// No reemplaza a Kafka ni a la outbox: es un doble determinista que permite a
// los casos de uso y a las pruebas no depender de tiempos ni de infraestructura.
package memoria

import (
	"context"
	"sync"

	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/compartido/consumidor"
	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/compartido/eventos"
)

// Bus acumula eventos hasta que se llama a Drenar.
type Bus struct {
	mu           sync.Mutex
	pendientes   []eventos.Evento
	suscriptores map[string][]consumidor.Manejador
}

// Nuevo crea un bus vacío.
func Nuevo() *Bus {
	return &Bus{suscriptores: make(map[string][]consumidor.Manejador)}
}

// Suscribir registra un manejador para un tópico.
func (b *Bus) Suscribir(topico string, m consumidor.Manejador) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.suscriptores[topico] = append(b.suscriptores[topico], m)
}

// Publicar encola el evento. Implementa eventos.Publicador.
func (b *Bus) Publicar(_ context.Context, ev eventos.Evento) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.pendientes = append(b.pendientes, ev)
	return nil
}

// Drenar entrega todos los eventos pendientes en orden FIFO y los elimina.
// Si un manejador publica eventos nuevos, también se entregan en esta llamada.
// El primer error de un manejador se devuelve tal cual.
func (b *Bus) Drenar(ctx context.Context) error {
	for {
		ev, manejadores, ok := b.siguiente()
		if !ok {
			return nil
		}
		for _, m := range manejadores {
			msg := consumidor.Mensaje{
				Topico:   ev.Topico,
				Clave:    ev.Clave,
				Tipo:     ev.Tipo,
				EventoID: ev.ID,
				Datos:    ev.Datos,
			}
			if err := m(ctx, msg); err != nil {
				return err
			}
		}
	}
}

func (b *Bus) siguiente() (eventos.Evento, []consumidor.Manejador, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if len(b.pendientes) == 0 {
		return eventos.Evento{}, nil, false
	}
	ev := b.pendientes[0]
	b.pendientes = b.pendientes[1:]

	manejadores := make([]consumidor.Manejador, len(b.suscriptores[ev.Topico]))
	copy(manejadores, b.suscriptores[ev.Topico])
	return ev, manejadores, true
}
