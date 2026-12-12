package consumidor

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

// KafkaConfig construye un consumidor de Kafka para un módulo.
type KafkaConfig struct {
	Modulo            string
	Brokers           []string
	Grupo             string
	Topicos           []string
	Manejadores       map[string]Manejador
	SchemaRegistryURL string
	Decodificador     Decodificador
	MaxIntentos       int
	Backoff           time.Duration
	Logger            *slog.Logger
}

// Kafka consume los tópicos del módulo y confirma el offset después de
// procesar cada mensaje.
type Kafka struct {
	cliente    *kgo.Client
	procesador *Procesador
	topicoDLQ  string
	modulo     string
	log        *slog.Logger
}

// NuevoKafka valida la configuración y crea el cliente de consumo.
func NuevoKafka(cfg KafkaConfig) (*Kafka, error) {
	if strings.TrimSpace(cfg.Modulo) == "" {
		return nil, errors.New("el consumidor necesita un módulo")
	}
	if strings.TrimSpace(cfg.Grupo) == "" {
		return nil, errors.New("el consumidor necesita un grupo")
	}
	if len(cfg.Brokers) == 0 {
		return nil, errors.New("el consumidor necesita brokers de Kafka")
	}
	if len(cfg.Topicos) == 0 {
		return nil, errors.New("el consumidor necesita al menos un tópico")
	}
	if len(cfg.Manejadores) == 0 {
		return nil, errors.New("el consumidor necesita al menos un manejador")
	}

	decodificador := cfg.Decodificador
	if decodificador == nil {
		if strings.TrimSpace(cfg.SchemaRegistryURL) == "" {
			return nil, errors.New("falta la URL de Schema Registry para decodificar Avro")
		}
		decodificador = NuevoDecodificadorAvro(cfg.SchemaRegistryURL)
	}

	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}

	cliente, err := kgo.NewClient(
		kgo.SeedBrokers(cfg.Brokers...),
		kgo.ConsumerGroup(cfg.Grupo),
		kgo.ConsumeTopics(cfg.Topicos...),
		kgo.DisableAutoCommit(),
		kgo.ClientID("ticketera-"+cfg.Modulo),
	)
	if err != nil {
		return nil, fmt.Errorf("crear cliente de Kafka: %w", err)
	}

	c := &Kafka{
		cliente:   cliente,
		topicoDLQ: "dlq." + cfg.Modulo,
		modulo:    cfg.Modulo,
		log:       logger,
	}

	procesador, err := NuevoProcesador(ProcesadorConfig{
		Manejadores:   cfg.Manejadores,
		Decodificador: decodificador,
		DLQ:           c,
		MaxIntentos:   cfg.MaxIntentos,
		Backoff:       cfg.Backoff,
		Logger:        logger,
	})
	if err != nil {
		cliente.Close()
		return nil, err
	}
	c.procesador = procesador
	return c, nil
}

// Ejecutar consume hasta que el contexto se cancele. El offset se confirma
// solo tras procesar con éxito (o tras publicar en la DLQ).
func (c *Kafka) Ejecutar(ctx context.Context) error {
	c.log.Info("consumidor iniciado", "modulo", c.modulo, "dlq", c.topicoDLQ)
	defer c.log.Info("consumidor detenido", "modulo", c.modulo)

	for {
		fetches := c.cliente.PollFetches(ctx)
		if ctx.Err() != nil {
			return nil
		}
		if errs := fetches.Errors(); len(errs) > 0 {
			return fmt.Errorf("consumir de Kafka: %v", errs)
		}

		var errProceso error
		fetches.EachRecord(func(registro *kgo.Record) {
			if errProceso != nil {
				return
			}
			if err := c.procesador.Procesar(ctx, crudoDe(registro)); err != nil {
				errProceso = err
				return
			}
			if err := c.cliente.CommitRecords(ctx, registro); err != nil {
				if ctx.Err() != nil {
					return
				}
				errProceso = fmt.Errorf(
					"confirmar offset %s/%d/%d: %w",
					registro.Topic, registro.Partition, registro.Offset, err,
				)
			}
		})
		if errProceso != nil {
			return errProceso
		}
	}
}

// Cerrar deja el grupo y libera las conexiones.
func (c *Kafka) Cerrar() {
	c.cliente.Close()
}

// PublicarDLQ conserva el mensaje original y añade el motivo y la posición.
func (c *Kafka) PublicarDLQ(ctx context.Context, crudo Crudo, motivo string, intentos int) error {
	encabezados := make([]kgo.RecordHeader, 0, len(crudo.Encabezados)+5)
	for clave, valor := range crudo.Encabezados {
		encabezados = append(encabezados, kgo.RecordHeader{Key: clave, Value: []byte(valor)})
	}
	encabezados = append(encabezados,
		kgo.RecordHeader{Key: "error_motivo", Value: []byte(motivo)},
		kgo.RecordHeader{Key: "error_intentos", Value: []byte(strconv.Itoa(intentos))},
		kgo.RecordHeader{Key: "origen_topico", Value: []byte(crudo.Topico)},
		kgo.RecordHeader{Key: "origen_particion", Value: []byte(strconv.Itoa(int(crudo.Particion)))},
		kgo.RecordHeader{Key: "origen_offset", Value: []byte(strconv.FormatInt(crudo.Offset, 10))},
	)

	registro := &kgo.Record{
		Topic:   c.topicoDLQ,
		Key:     crudo.Clave,
		Value:   crudo.Valor,
		Headers: encabezados,
	}
	if err := c.cliente.ProduceSync(ctx, registro).FirstErr(); err != nil {
		return fmt.Errorf("producir en %s: %w", c.topicoDLQ, err)
	}
	return nil
}

func crudoDe(registro *kgo.Record) Crudo {
	encabezados := make(map[string]string, len(registro.Headers))
	for _, encabezado := range registro.Headers {
		encabezados[encabezado.Key] = string(encabezado.Value)
	}
	return Crudo{
		Topico:      registro.Topic,
		Particion:   registro.Partition,
		Offset:      registro.Offset,
		Clave:       registro.Key,
		Valor:       registro.Value,
		Encabezados: encabezados,
	}
}

var _ PublicadorDLQ = (*Kafka)(nil)
