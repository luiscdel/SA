package consumidor

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/compartido/correlacion"
	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/compartido/eventos"
)

// Crudo es un mensaje de Kafka antes de decodificarse.
type Crudo struct {
	Topico      string
	Particion   int32
	Offset      int64
	Clave       []byte
	Valor       []byte
	Encabezados map[string]string
}

// Decodificador convierte los bytes Avro en el struct del evento.
type Decodificador interface {
	Decodificar(tipo string, valor []byte) (any, error)
}

// PublicadorDLQ publica el mensaje original en la cola de errores del módulo.
type PublicadorDLQ interface {
	PublicarDLQ(ctx context.Context, crudo Crudo, motivo string, intentos int) error
}

// ProcesadorConfig construye el marco de procesamiento de mensajes.
type ProcesadorConfig struct {
	Manejadores   map[string]Manejador
	Decodificador Decodificador
	DLQ           PublicadorDLQ
	MaxIntentos   int
	Backoff       time.Duration
	Logger        *slog.Logger
}

// Procesador aplica la política de errores del ADR-0021 sobre cada mensaje.
type Procesador struct {
	manejadores   map[string]Manejador
	decodificador Decodificador
	dlq           PublicadorDLQ
	maxIntentos   int
	backoff       time.Duration
	log           *slog.Logger
}

// NuevoProcesador valida la configuración del marco.
func NuevoProcesador(cfg ProcesadorConfig) (*Procesador, error) {
	if cfg.Decodificador == nil {
		return nil, errors.New("el procesador necesita un decodificador")
	}
	if cfg.DLQ == nil {
		return nil, errors.New("el procesador necesita un publicador de DLQ")
	}
	if len(cfg.Manejadores) == 0 {
		return nil, errors.New("el procesador necesita al menos un manejador")
	}

	intentos := cfg.MaxIntentos
	if intentos <= 0 {
		intentos = 5
	}
	backoff := cfg.Backoff
	if backoff <= 0 {
		backoff = 250 * time.Millisecond
	}
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}

	return &Procesador{
		manejadores:   cfg.Manejadores,
		decodificador: cfg.Decodificador,
		dlq:           cfg.DLQ,
		maxIntentos:   intentos,
		backoff:       backoff,
		log:           logger,
	}, nil
}

// Procesar maneja un mensaje. Devuelve nil cuando el offset puede confirmarse
// (incluido el caso en que el mensaje terminó en la DLQ) y un error cuando no
// debe confirmarse y conviene detenerse o reintentar la entrega.
func (p *Procesador) Procesar(ctx context.Context, crudo Crudo) error {
	ctx, mensaje, err := p.armarMensaje(ctx, crudo)
	if err != nil {
		p.log.Error("mensaje inválido, se envía a la DLQ",
			"topico", crudo.Topico, "particion", crudo.Particion,
			"offset", crudo.Offset, "err", err)
		return p.aDLQ(ctx, crudo, "decodificar: "+err.Error(), 0)
	}

	manejador, ok := p.manejadores[crudo.Topico]
	if !ok {
		motivo := fmt.Sprintf("no hay manejador para el tópico %s", crudo.Topico)
		p.log.Error(motivo, "evento_id", mensaje.EventoID)
		return p.aDLQ(ctx, crudo, motivo, 0)
	}

	for intento := 1; ; intento++ {
		err := manejador(ctx, mensaje)
		if err == nil {
			p.log.Debug("mensaje procesado",
				"topico", crudo.Topico, "evento_id", mensaje.EventoID, "intentos", intento)
			return nil
		}

		if errors.Is(err, ErrDescartable) {
			p.log.Error("mensaje descartable, se envía a la DLQ",
				"topico", crudo.Topico, "evento_id", mensaje.EventoID, "err", err)
			return p.aDLQ(ctx, crudo, err.Error(), intento)
		}

		if intento >= p.maxIntentos {
			p.log.Error("se agotaron los reintentos, se envía a la DLQ",
				"topico", crudo.Topico, "evento_id", mensaje.EventoID,
				"intentos", intento, "err", err)
			return p.aDLQ(ctx, crudo, err.Error(), intento)
		}

		p.log.Warn("mensaje reintentable, se reintenta",
			"topico", crudo.Topico, "evento_id", mensaje.EventoID,
			"intento", intento, "err", err)

		if err := esperar(ctx, p.backoff); err != nil {
			return err
		}
	}
}

func (p *Procesador) armarMensaje(ctx context.Context, crudo Crudo) (context.Context, Mensaje, error) {
	tipo := crudo.Encabezados["tipo_evento"]
	if tipo == "" {
		return ctx, Mensaje{}, errors.New("falta el encabezado tipo_evento")
	}

	eventoID, err := uuid.Parse(crudo.Encabezados["evento_id"])
	if err != nil {
		return ctx, Mensaje{}, fmt.Errorf("evento_id inválido: %w", err)
	}

	datos, err := p.decodificador.Decodificar(tipo, crudo.Valor)
	if err != nil {
		return ctx, Mensaje{}, err
	}
	if evento, ok := datos.(eventos.ConEventoID); ok && evento.IDEvento() != eventoID.String() {
		return ctx, Mensaje{}, fmt.Errorf(
			"evento_id del payload (%s) no coincide con el encabezado (%s)",
			evento.IDEvento(), eventoID,
		)
	}

	correlationID := crudo.Encabezados[correlacion.ClaveEncabezadoKafka]
	ctx = correlacion.Con(ctx, correlationID)

	return ctx, Mensaje{
		Topico:        crudo.Topico,
		Clave:         string(crudo.Clave),
		Tipo:          tipo,
		CorrelationID: correlationID,
		EventoID:      eventoID,
		Datos:         datos,
	}, nil
}

func (p *Procesador) aDLQ(ctx context.Context, crudo Crudo, motivo string, intentos int) error {
	if err := p.dlq.PublicarDLQ(ctx, crudo, motivo, intentos); err != nil {
		return fmt.Errorf("publicar en DLQ: %w", err)
	}
	return nil
}

func esperar(ctx context.Context, duracion time.Duration) error {
	temporizador := time.NewTimer(duracion)
	defer temporizador.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-temporizador.C:
		return nil
	}
}
