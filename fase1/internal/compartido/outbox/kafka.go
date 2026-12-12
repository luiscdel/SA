package outbox

import (
	"context"
	"errors"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

type productorKafka struct {
	cliente *kgo.Client
}

// NuevoProductorKafka crea un productor idempotente con acks=all.
func NuevoProductorKafka(brokers []string) (Productor, error) {
	if len(brokers) == 0 {
		return nil, errors.New("no hay brokers de Kafka configurados")
	}

	cliente, err := kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		kgo.RequiredAcks(kgo.AllISRAcks()),
		kgo.RecordDeliveryTimeout(15*time.Second),
		kgo.ProducerLinger(0),
	)
	if err != nil {
		return nil, err
	}
	return &productorKafka{cliente: cliente}, nil
}

func (p *productorKafka) Publicar(ctx context.Context, registros []Registro) error {
	if len(registros) == 0 {
		return nil
	}

	lote := make([]*kgo.Record, 0, len(registros))
	for _, registro := range registros {
		record := &kgo.Record{
			Topic: registro.Topico,
			Key:   []byte(registro.Clave),
			Value: registro.Valor,
		}
		for clave, valor := range registro.Encabezados {
			record.Headers = append(record.Headers, kgo.RecordHeader{
				Key:   clave,
				Value: []byte(valor),
			})
		}
		lote = append(lote, record)
	}

	return p.cliente.ProduceSync(ctx, lote...).FirstErr()
}

func (p *productorKafka) Cerrar() {
	p.cliente.Close()
}
