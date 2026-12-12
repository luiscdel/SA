package tx

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Ejecutor es lo que usan los repositorios: la transacción si el contexto la
// trae, o el pool en caso contrario.
type Ejecutor interface {
	Exec(ctx context.Context, sql string, argumentos ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, argumentos ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, argumentos ...any) pgx.Row
}

// GestorPostgres implementa Gestor sobre un pool de pgx.
type GestorPostgres struct {
	pool *pgxpool.Pool
}

// NuevoGestor crea el gestor de transacciones.
func NuevoGestor(pool *pgxpool.Pool) *GestorPostgres {
	return &GestorPostgres{pool: pool}
}

type claveTx struct{}

// EnTransaccion ejecuta fn dentro de una transacción. Si el contexto ya trae
// una transacción, la reutiliza (anidamiento seguro). Si fn devuelve error o
// hace panic, la transacción se revierte.
func (g *GestorPostgres) EnTransaccion(ctx context.Context, fn func(context.Context) error) error {
	if _, ok := ctx.Value(claveTx{}).(pgx.Tx); ok {
		return fn(ctx)
	}

	transaccion, err := g.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("iniciar transacción: %w", err)
	}

	ctxTx := context.WithValue(ctx, claveTx{}, transaccion)
	defer func() {
		// Después de un Commit exitoso, Rollback es un no-op.
		_ = transaccion.Rollback(context.WithoutCancel(ctxTx))
	}()

	if err := fn(ctxTx); err != nil {
		return err
	}
	if err := transaccion.Commit(ctxTx); err != nil {
		return fmt.Errorf("confirmar transacción: %w", err)
	}
	return nil
}

// Ejecutor devuelve la transacción del contexto o, si no hay, el pool.
func (g *GestorPostgres) Ejecutor(ctx context.Context) Ejecutor {
	if transaccion, ok := ctx.Value(claveTx{}).(pgx.Tx); ok {
		return transaccion
	}
	return g.pool
}

// Pool expone el pool para el cableado (por ejemplo, para el healthcheck).
func (g *GestorPostgres) Pool() *pgxpool.Pool {
	return g.pool
}

var _ Gestor = (*GestorPostgres)(nil)
