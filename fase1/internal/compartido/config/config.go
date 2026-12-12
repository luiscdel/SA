// Package config carga la configuración del monolito desde variables de
// entorno TICKETERA_*, con valores por defecto y validación al arrancar.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config agrupa toda la configuración del monolito.
type Config struct {
	GRPCAddr              string
	LogLevel              string
	DB                    DB
	KafkaBrokers          []string
	SchemaRegistryURL     string
	RedisAddr             string
	OIDC                  OIDC
	ReservaTTL            time.Duration
	ExpiracionIntervalo   time.Duration
	MaxCuposPorReserva    int
	PagoMargenVencimiento time.Duration
	PagosModo             string
	PagosLatencia         time.Duration
	OutboxIntervalo       time.Duration
}

// DB es la conexión a PostgreSQL del módulo.
type DB struct {
	Host     string
	Port     int
	Name     string
	User     string
	Password string
}

// OIDC es la configuración para validar los tokens de Keycloak.
type OIDC struct {
	Issuer   string
	JWKSURL  string
	Audience string
}

// Cargar lee la configuración del entorno y falla si algo obligatorio falta o
// es inválido.
func Cargar() (Config, error) {
	return cargar(os.LookupEnv)
}

type buscarFunc func(string) (string, bool)

func cargar(buscar buscarFunc) (Config, error) {
	var cfg Config
	var err error

	cfg.GRPCAddr = texto(buscar, "TICKETERA_GRPC_ADDR", ":50051")
	cfg.LogLevel = strings.ToLower(texto(buscar, "TICKETERA_LOG_LEVEL", "info"))

	cfg.DB.Host = texto(buscar, "TICKETERA_DB_HOST", "localhost")
	if cfg.DB.Port, err = entero(buscar, "TICKETERA_DB_PORT", 5432); err != nil {
		return Config{}, err
	}
	if cfg.DB.Name, err = requerido(buscar, "TICKETERA_DB_NAME"); err != nil {
		return Config{}, err
	}
	if cfg.DB.User, err = requerido(buscar, "TICKETERA_DB_USER"); err != nil {
		return Config{}, err
	}
	if cfg.DB.Password, err = requerido(buscar, "TICKETERA_DB_PASSWORD"); err != nil {
		return Config{}, err
	}

	cfg.KafkaBrokers = separar(texto(buscar, "TICKETERA_KAFKA_BROKERS", "localhost:29092"))
	cfg.SchemaRegistryURL = texto(buscar, "TICKETERA_SCHEMA_REGISTRY_URL", "http://localhost:8081")
	cfg.RedisAddr = texto(buscar, "TICKETERA_REDIS_ADDR", "localhost:6379")

	cfg.OIDC.Issuer = texto(buscar, "TICKETERA_OIDC_ISSUER", "http://localhost:8080/realms/ticketera")
	cfg.OIDC.JWKSURL = texto(buscar, "TICKETERA_OIDC_JWKS_URL", "http://localhost:8080/realms/ticketera/protocol/openid-connect/certs")
	cfg.OIDC.Audience = texto(buscar, "TICKETERA_OIDC_AUDIENCE", "ticketera-api")

	if cfg.ReservaTTL, err = duracion(buscar, "TICKETERA_RESERVA_TTL", 10*time.Minute); err != nil {
		return Config{}, err
	}
	if cfg.ExpiracionIntervalo, err = duracion(buscar, "TICKETERA_EXPIRACION_INTERVALO", 30*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.MaxCuposPorReserva, err = entero(buscar, "TICKETERA_MAX_CUPOS_POR_RESERVA", 6); err != nil {
		return Config{}, err
	}
	if cfg.PagoMargenVencimiento, err = duracion(buscar, "TICKETERA_PAGO_MARGEN_VENCIMIENTO", 30*time.Second); err != nil {
		return Config{}, err
	}
	cfg.PagosModo = strings.ToLower(texto(buscar, "TICKETERA_PAGOS_MODO", "reglas"))
	if cfg.PagosLatencia, err = milisegundos(buscar, "TICKETERA_PAGOS_LATENCIA_MS", 0); err != nil {
		return Config{}, err
	}
	if cfg.OutboxIntervalo, err = duracion(buscar, "TICKETERA_OUTBOX_INTERVALO", 500*time.Millisecond); err != nil {
		return Config{}, err
	}

	if err := cfg.validar(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) validar() error {
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("TICKETERA_LOG_LEVEL inválido: %q (use debug, info, warn o error)", c.LogLevel)
	}
	if c.GRPCAddr == "" {
		return fmt.Errorf("TICKETERA_GRPC_ADDR no puede estar vacío")
	}
	if c.DB.Port < 1 || c.DB.Port > 65535 {
		return fmt.Errorf("TICKETERA_DB_PORT fuera de rango: %d", c.DB.Port)
	}
	if len(c.KafkaBrokers) == 0 {
		return fmt.Errorf("TICKETERA_KAFKA_BROKERS no puede estar vacío")
	}
	if c.SchemaRegistryURL == "" {
		return fmt.Errorf("TICKETERA_SCHEMA_REGISTRY_URL no puede estar vacío")
	}
	if c.RedisAddr == "" {
		return fmt.Errorf("TICKETERA_REDIS_ADDR no puede estar vacío")
	}
	if c.OIDC.Issuer == "" || c.OIDC.JWKSURL == "" || c.OIDC.Audience == "" {
		return fmt.Errorf("la configuración OIDC está incompleta")
	}
	if c.ReservaTTL <= 0 {
		return fmt.Errorf("TICKETERA_RESERVA_TTL debe ser mayor que cero")
	}
	if c.ExpiracionIntervalo <= 0 {
		return fmt.Errorf("TICKETERA_EXPIRACION_INTERVALO debe ser mayor que cero")
	}
	if c.MaxCuposPorReserva <= 0 {
		return fmt.Errorf("TICKETERA_MAX_CUPOS_POR_RESERVA debe ser mayor que cero")
	}
	if c.PagoMargenVencimiento < 0 {
		return fmt.Errorf("TICKETERA_PAGO_MARGEN_VENCIMIENTO no puede ser negativo")
	}
	switch c.PagosModo {
	case "reglas", "aprobar", "rechazar", "aleatorio":
	default:
		return fmt.Errorf("TICKETERA_PAGOS_MODO inválido: %q (use reglas, aprobar, rechazar o aleatorio)", c.PagosModo)
	}
	if c.PagosLatencia < 0 {
		return fmt.Errorf("TICKETERA_PAGOS_LATENCIA_MS no puede ser negativo")
	}
	if c.OutboxIntervalo <= 0 {
		return fmt.Errorf("TICKETERA_OUTBOX_INTERVALO debe ser mayor que cero")
	}
	return nil
}

func texto(buscar buscarFunc, clave, porDefecto string) string {
	if v, ok := buscar(clave); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return porDefecto
}

func requerido(buscar buscarFunc, clave string) (string, error) {
	v, ok := buscar(clave)
	if !ok || strings.TrimSpace(v) == "" {
		return "", fmt.Errorf("falta la variable obligatoria %s", clave)
	}
	return strings.TrimSpace(v), nil
}

func entero(buscar buscarFunc, clave string, porDefecto int) (int, error) {
	v := texto(buscar, clave, "")
	if v == "" {
		return porDefecto, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("%s no es un entero válido: %q", clave, v)
	}
	return n, nil
}

func duracion(buscar buscarFunc, clave string, porDefecto time.Duration) (time.Duration, error) {
	v := texto(buscar, clave, "")
	if v == "" {
		return porDefecto, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("%s no es una duración válida: %q", clave, v)
	}
	return d, nil
}

func milisegundos(buscar buscarFunc, clave string, porDefecto int) (time.Duration, error) {
	n, err := entero(buscar, clave, porDefecto)
	if err != nil {
		return 0, err
	}
	return time.Duration(n) * time.Millisecond, nil
}

func separar(valor string) []string {
	partes := strings.Split(valor, ",")
	limpias := make([]string, 0, len(partes))
	for _, p := range partes {
		if p = strings.TrimSpace(p); p != "" {
			limpias = append(limpias, p)
		}
	}
	return limpias
}
