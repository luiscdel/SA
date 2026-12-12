package consumidor

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/hamba/avro/v2"

	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/compartido/eventos"
)

// DecodificadorAvro lee el id de esquema Confluente, obtiene el esquema de
// Schema Registry y deserializa el payload con el struct del evento.
type DecodificadorAvro struct {
	baseURL string
	cliente *http.Client

	mu    sync.Mutex
	cache map[uint32]avro.Schema
}

// NuevoDecodificadorAvro crea un decodificador para la URL de Schema Registry.
func NuevoDecodificadorAvro(baseURL string) *DecodificadorAvro {
	return &DecodificadorAvro{
		baseURL: strings.TrimRight(baseURL, "/"),
		cliente: &http.Client{Timeout: 10 * time.Second},
		cache:   make(map[uint32]avro.Schema),
	}
}

// Decodificar valida el framing Confluente y deserializa el evento.
func (d *DecodificadorAvro) Decodificar(tipo string, valor []byte) (any, error) {
	if len(valor) < 5 {
		return nil, fmt.Errorf("payload Avro demasiado corto: %d bytes", len(valor))
	}
	if valor[0] != 0 {
		return nil, fmt.Errorf("byte mágico Confluente inválido: %d", valor[0])
	}

	destino, ok := eventos.NuevoPayload(tipo)
	if !ok {
		return nil, fmt.Errorf("tipo de evento desconocido: %s", tipo)
	}

	id := binary.BigEndian.Uint32(valor[1:5])
	esquema, err := d.esquema(id)
	if err != nil {
		return nil, err
	}
	if err := avro.Unmarshal(esquema, valor[5:], destino); err != nil {
		return nil, fmt.Errorf("deserializar Avro: %w", err)
	}

	evento, ok := destino.(eventos.ConEventoID)
	if !ok || evento.IDEvento() == "" {
		return nil, errors.New("el evento Avro no trae evento_id")
	}
	return destino, nil
}

func (d *DecodificadorAvro) esquema(id uint32) (avro.Schema, error) {
	d.mu.Lock()
	if esquema, ok := d.cache[id]; ok {
		d.mu.Unlock()
		return esquema, nil
	}
	d.mu.Unlock()

	esquema, err := d.resolver(id)
	if err != nil {
		return nil, err
	}

	d.mu.Lock()
	d.cache[id] = esquema
	d.mu.Unlock()
	return esquema, nil
}

func (d *DecodificadorAvro) resolver(id uint32) (avro.Schema, error) {
	destino := fmt.Sprintf("%s/schemas/ids/%d", d.baseURL, id)
	respuesta, err := d.cliente.Get(destino)
	if err != nil {
		return nil, fmt.Errorf("consultar Schema Registry: %w", err)
	}
	defer func() { _ = respuesta.Body.Close() }()

	cuerpo, err := io.ReadAll(respuesta.Body)
	if err != nil {
		return nil, fmt.Errorf("leer respuesta de Schema Registry: %w", err)
	}
	if respuesta.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("schema registry respondió %d: %s",
			respuesta.StatusCode, strings.TrimSpace(string(cuerpo)))
	}

	var documento struct {
		Schema string `json:"schema"`
	}
	if err := json.Unmarshal(cuerpo, &documento); err != nil {
		return nil, fmt.Errorf("decodificar respuesta de Schema Registry: %w", err)
	}
	if strings.TrimSpace(documento.Schema) == "" {
		return nil, errors.New("el schema registry devolvió un esquema vacío")
	}

	esquema, err := avro.Parse(documento.Schema)
	if err != nil {
		return nil, fmt.Errorf("parsear esquema %d: %w", id, err)
	}
	return esquema, nil
}

var _ Decodificador = (*DecodificadorAvro)(nil)
