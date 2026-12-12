package outbox

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/hamba/avro/v2"

	"github.com/AllVides/GRUPO18_SOFTWARE_AVANZADO_PROYECTO/fase1/internal/compartido/eventos"
)

// EsquemaResuelto asocia el id de Schema Registry con el esquema Avro parseado.
type EsquemaResuelto struct {
	ID     int
	Schema avro.Schema
}

// ResolverEsquemas consulta Schema Registry y devuelve un esquema por subject
// `<topico>-value`. Falla si falta alguno (el monolito no debe arrancar a medias).
func ResolverEsquemas(ctx context.Context, baseURL string) (map[string]EsquemaResuelto, error) {
	if strings.TrimSpace(baseURL) == "" {
		return nil, errors.New("la URL de Schema Registry está vacía")
	}
	cliente := &http.Client{Timeout: 5 * time.Second}

	resueltos := make(map[string]EsquemaResuelto, len(eventos.Contratos()))
	for _, contrato := range eventos.Contratos() {
		id, texto, err := ultimaVersion(ctx, cliente, baseURL, contrato.Subject)
		if err != nil {
			return nil, fmt.Errorf("resolver %s: %w", contrato.Subject, err)
		}
		esquema, err := avro.Parse(texto)
		if err != nil {
			return nil, fmt.Errorf("parsear el esquema %s: %w", contrato.Subject, err)
		}
		resueltos[contrato.Subject] = EsquemaResuelto{ID: id, Schema: esquema}
	}
	return resueltos, nil
}

// CodificarConfluente antepone el byte mágico 0 y el id del esquema en 4 bytes
// big-endian, como espera cualquier consumidor Confluent.
func CodificarConfluente(id int, datos []byte) ([]byte, error) {
	if id <= 0 || int64(id) > math.MaxUint32 {
		return nil, fmt.Errorf("id de esquema inválido: %d", id)
	}
	salida := make([]byte, 5+len(datos))
	salida[0] = 0
	binary.BigEndian.PutUint32(salida[1:5], uint32(id))
	copy(salida[5:], datos)
	return salida, nil
}

type versionEsquema struct {
	ID     int    `json:"id"`
	Schema string `json:"schema"`
}

func ultimaVersion(ctx context.Context, cliente *http.Client, baseURL, subject string) (int, string, error) {
	destino := strings.TrimRight(baseURL, "/") + "/subjects/" + url.PathEscape(subject) + "/versions/latest"
	peticion, err := http.NewRequestWithContext(ctx, http.MethodGet, destino, nil)
	if err != nil {
		return 0, "", err
	}

	respuesta, err := cliente.Do(peticion)
	if err != nil {
		return 0, "", err
	}
	defer func() { _ = respuesta.Body.Close() }()

	cuerpo, err := io.ReadAll(io.LimitReader(respuesta.Body, 1<<20))
	if err != nil {
		return 0, "", err
	}
	if respuesta.StatusCode != http.StatusOK {
		return 0, "", fmt.Errorf("schema registry respondió %d: %s", respuesta.StatusCode, strings.TrimSpace(string(cuerpo)))
	}

	var version versionEsquema
	if err := json.Unmarshal(cuerpo, &version); err != nil {
		return 0, "", fmt.Errorf("decodificar respuesta de Schema Registry: %w", err)
	}
	if version.ID <= 0 || version.Schema == "" {
		return 0, "", errors.New("respuesta de Schema Registry incompleta")
	}
	return version.ID, version.Schema, nil
}
