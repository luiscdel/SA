package idempotencia

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// ClienteRedis implementa Cache sobre go-redis con timeouts cortos: Redis es
// una optimización y no debe frenar el consumo si está caído.
type ClienteRedis struct {
	cliente *redis.Client
}

// NuevoClienteRedis crea el cliente apuntando a addr.
func NuevoClienteRedis(addr string) *ClienteRedis {
	return &ClienteRedis{cliente: redis.NewClient(&redis.Options{
		Addr:                  addr,
		DialTimeout:           500 * time.Millisecond,
		ReadTimeout:           500 * time.Millisecond,
		WriteTimeout:          500 * time.Millisecond,
		MaxRetries:            -1,
		DialerRetries:         1,
		ContextTimeoutEnabled: true,
	})}
}

// Existe consulta la marca rápida.
func (c *ClienteRedis) Existe(ctx context.Context, clave string) (bool, error) {
	n, err := c.cliente.Exists(ctx, clave).Result()
	return n > 0, err
}

// Marcar escribe SET NX EX. Si la clave ya existe no es un error.
func (c *ClienteRedis) Marcar(ctx context.Context, clave string, ttl time.Duration) error {
	_, err := c.cliente.SetNX(ctx, clave, "1", ttl).Result()
	return err
}

// Ping comprueba la conectividad.
func (c *ClienteRedis) Ping(ctx context.Context) error {
	return c.cliente.Ping(ctx).Err()
}

// Cerrar libera el cliente.
func (c *ClienteRedis) Cerrar() error {
	return c.cliente.Close()
}

var _ Cache = (*ClienteRedis)(nil)
