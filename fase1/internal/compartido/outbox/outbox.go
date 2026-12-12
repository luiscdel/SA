// Package outbox implementa el publicador en segundo plano que mueve las filas
// pendientes de la tabla outbox hacia Kafka.
package outbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/hamba/avro/v2"
	"github.com/jackc/pgx/v5"

	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/compartido/correlacion"
	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/compartido/eventos"
	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/compartido/tx"
)

const (
	tamanoLote     = 100
	backoffInicial = 500 * time.Millisecond
	backoffMaximo  = 30 * time.Second
)

// Registro es un mensaje listo para publicarse en Kafka.
type Registro struct {
	Topico      string
	Clave       string
	Valor       []byte
	Encabezados map[string]string
}

// Productor abstrae el envío a Kafka para poder probar el publicador.
type Productor interface {
	Publicar(ctx context.Context, registros []Registro) error
	Cerrar()
}

// Config construye un publicador de outbox para un módulo y su esquema.
type Config struct {
	Gestor            *tx.GestorPostgres
	Esquema           string
	Modulo            string
	Productor         Productor
	Brokers           []string
	SchemaRegistryURL string
	Esquemas          map[string]EsquemaResuelto
	Intervalo         time.Duration
	Logger            *slog.Logger
}

// Publicador lee lotes de la outbox y los publica en Kafka.
type Publicador struct {
	gestor    *tx.GestorPostgres
	esquema   string
	modulo    string
	productor Productor
	esquemas  map[string]EsquemaResuelto
	intervalo time.Duration
	log       *slog.Logger
	tabla     string
}

// Nuevo valida la configuración, resuelve los esquemas y crea el productor.
func Nuevo(ctx context.Context, cfg Config) (*Publicador, error) {
	if cfg.Gestor == nil {
		return nil, errors.New("el publicador de outbox necesita un gestor de transacciones")
	}
	if strings.TrimSpace(cfg.Esquema) == "" {
		return nil, errors.New("el publicador de outbox necesita un esquema")
	}
	if strings.TrimSpace(cfg.Modulo) == "" {
		return nil, errors.New("el publicador de outbox necesita un módulo")
	}

	intervalo := cfg.Intervalo
	if intervalo <= 0 {
		intervalo = 500 * time.Millisecond
	}

	esquemas := cfg.Esquemas
	if esquemas == nil {
		if strings.TrimSpace(cfg.SchemaRegistryURL) == "" {
			return nil, errors.New("falta la URL de Schema Registry para resolver los esquemas")
		}
		resueltos, err := ResolverEsquemas(ctx, cfg.SchemaRegistryURL)
		if err != nil {
			return nil, err
		}
		esquemas = resueltos
	}

	productor := cfg.Productor
	if productor == nil {
		nuevo, err := NuevoProductorKafka(cfg.Brokers)
		if err != nil {
			return nil, fmt.Errorf("crear productor de Kafka: %w", err)
		}
		productor = nuevo
	}

	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}

	return &Publicador{
		gestor:    cfg.Gestor,
		esquema:   cfg.Esquema,
		modulo:    cfg.Modulo,
		productor: productor,
		esquemas:  esquemas,
		intervalo: intervalo,
		log:       logger,
		tabla:     pgx.Identifier{cfg.Esquema, "outbox"}.Sanitize(),
	}, nil
}

// Ejecutar publica lotes hasta que el contexto se cancele. Si un lote falla,
// las filas quedan pendientes y se reintentan con backoff exponencial.
func (p *Publicador) Ejecutar(ctx context.Context) error {
	p.log.Info("publicador de outbox iniciado",
		"esquema", p.esquema, "modulo", p.modulo, "intervalo", p.intervalo)
	defer p.log.Info("publicador de outbox detenido", "esquema", p.esquema)

	backoff := backoffInicial
	for {
		if ctx.Err() != nil {
			return nil
		}

		publicados, err := p.procesarLote(ctx)
		espera := p.intervalo
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			p.log.Error("fallo al publicar un lote de outbox",
				"err", err, "filas", publicados, "espera", backoff)
			espera = backoff
			backoff *= 2
			if backoff > backoffMaximo {
				backoff = backoffMaximo
			}
		} else {
			backoff = backoffInicial
		}

		temporizador := time.NewTimer(espera)
		select {
		case <-ctx.Done():
			temporizador.Stop()
			return nil
		case <-temporizador.C:
		}
	}
}

// Cerrar libera el productor.
func (p *Publicador) Cerrar() {
	p.productor.Cerrar()
}

type filaOutbox struct {
	Seq           int64
	ID            string
	Tipo          string
	Topico        string
	Clave         string
	Payload       []byte
	CorrelationID string
}

func (p *Publicador) procesarLote(ctx context.Context) (int, error) {
	var filas []filaOutbox

	err := p.gestor.EnTransaccion(ctx, func(ctx context.Context) error {
		ejecutor := p.gestor.Ejecutor(ctx)
		consulta := fmt.Sprintf(`
			SELECT seq, id::text, tipo_evento, topico, clave, payload, correlation_id
			FROM %s
			WHERE publicado_en IS NULL
			ORDER BY seq
			LIMIT $1
			FOR UPDATE SKIP LOCKED`, p.tabla)

		rows, err := ejecutor.Query(ctx, consulta, tamanoLote)
		if err != nil {
			return fmt.Errorf("leer outbox: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var fila filaOutbox
			var correlationID *string
			if err := rows.Scan(
				&fila.Seq, &fila.ID, &fila.Tipo, &fila.Topico,
				&fila.Clave, &fila.Payload, &correlationID,
			); err != nil {
				return fmt.Errorf("leer fila de outbox: %w", err)
			}
			if correlationID != nil {
				fila.CorrelationID = *correlationID
			}
			filas = append(filas, fila)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("recorrer outbox: %w", err)
		}
		rows.Close()

		if len(filas) == 0 {
			return nil
		}

		registros := make([]Registro, 0, len(filas))
		secuencias := make([]int64, 0, len(filas))
		for _, fila := range filas {
			registro, err := p.aRegistro(fila)
			if err != nil {
				return fmt.Errorf("preparar evento %s (%s): %w", fila.ID, fila.Tipo, err)
			}
			registros = append(registros, registro)
			secuencias = append(secuencias, fila.Seq)
		}

		if err := p.productor.Publicar(ctx, registros); err != nil {
			return fmt.Errorf("publicar lote: %w", err)
		}

		marcar := fmt.Sprintf(`
			UPDATE %s
			SET publicado_en = now()
			WHERE seq = ANY($1::bigint[])`, p.tabla)
		if _, err := ejecutor.Exec(ctx, marcar, secuencias); err != nil {
			return fmt.Errorf("marcar lote como publicado: %w", err)
		}
		return nil
	})
	if err != nil {
		p.registrarFallo(ctx, filas, err)
		return 0, err
	}

	if len(filas) > 0 {
		p.log.Info("lote de outbox publicado", "filas", len(filas), "esquema", p.esquema)
	}
	return len(filas), nil
}

func (p *Publicador) aRegistro(fila filaOutbox) (Registro, error) {
	subject := fila.Topico + "-value"
	esquema, ok := p.esquemas[subject]
	if !ok {
		return Registro{}, fmt.Errorf("no hay esquema para el subject %s", subject)
	}

	valor, ok := eventos.NuevoPayload(fila.Tipo)
	if !ok {
		return Registro{}, fmt.Errorf("tipo de evento desconocido: %s", fila.Tipo)
	}
	if err := json.Unmarshal(fila.Payload, valor); err != nil {
		return Registro{}, fmt.Errorf("decodificar payload JSON: %w", err)
	}

	datos, err := avro.Marshal(esquema.Schema, valor)
	if err != nil {
		return Registro{}, fmt.Errorf("serializar a Avro: %w", err)
	}
	bytesConfluent, err := CodificarConfluente(esquema.ID, datos)
	if err != nil {
		return Registro{}, err
	}

	encabezados := map[string]string{
		"evento_id":     fila.ID,
		"tipo_evento":   fila.Tipo,
		"modulo_origen": p.modulo,
	}
	if fila.CorrelationID != "" {
		encabezados[correlacion.ClaveEncabezadoKafka] = fila.CorrelationID
	}

	p.log.Debug("evento de outbox preparado",
		"evento_id", fila.ID,
		"tipo_evento", fila.Tipo,
		"topico", fila.Topico,
		"correlation_id", fila.CorrelationID,
	)

	return Registro{
		Topico:      fila.Topico,
		Clave:       fila.Clave,
		Valor:       bytesConfluent,
		Encabezados: encabezados,
	}, nil
}

func (p *Publicador) registrarFallo(ctx context.Context, filas []filaOutbox, causa error) {
	if len(filas) == 0 {
		return
	}

	secuencias := make([]int64, 0, len(filas))
	for _, fila := range filas {
		secuencias = append(secuencias, fila.Seq)
	}
	mensaje := truncar(causa.Error(), 1000)

	ctxFallo, cancelar := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancelar()

	actualizar := fmt.Sprintf(`
		UPDATE %s
		SET intentos = intentos + 1, ultimo_error = $1
		WHERE seq = ANY($2::bigint[])`, p.tabla)

	err := p.gestor.EnTransaccion(ctxFallo, func(ctx context.Context) error {
		_, err := p.gestor.Ejecutor(ctx).Exec(ctx, actualizar, mensaje, secuencias)
		return err
	})
	if err != nil {
		p.log.Error("no se pudo registrar el fallo de outbox", "err", err, "esquema", p.esquema)
	}
}

func truncar(texto string, maximo int) string {
	if len(texto) <= maximo {
		return texto
	}
	return texto[:maximo]
}
