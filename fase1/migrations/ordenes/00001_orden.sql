-- +goose Up
-- Esquema `ordenes`. reserva_id, zona_id y evento_id son UUID lógicos (sin FK).
-- `outbox` y `eventos_procesados` vienen de la plantilla del Carril A (migración 00002).

CREATE TABLE ordenes.orden (
    orden_id          UUID PRIMARY KEY,
    reserva_id        UUID NOT NULL,
    comprador_id      TEXT NOT NULL,             -- sub del token
    evento_id         UUID NOT NULL,
    zona_id           UUID NOT NULL,
    cantidad          INT  NOT NULL CHECK (cantidad > 0),
    monto_centavos    BIGINT NOT NULL CHECK (monto_centavos > 0),
    moneda            CHAR(3) NOT NULL,
    tarjeta_ultimos4  CHAR(4) NOT NULL CHECK (tarjeta_ultimos4 ~ '^[0-9]{4}$'),
    estado            TEXT NOT NULL CHECK (estado IN ('PENDIENTE', 'PAGADA', 'COMPLETADA', 'RECHAZADA', 'CANCELADA')),
    motivo_rechazo    TEXT CHECK (motivo_rechazo IN ('TARJETA_REBOTADA', 'FONDOS_INSUFICIENTES', 'RESERVA_EXPIRADA', 'DESCONOCIDO')),
    boleto_id         UUID,
    codigo_qr         TEXT,
    boleto_emitido_en TIMESTAMPTZ,
    reserva_expira_en TIMESTAMPTZ NOT NULL,
    creada_en         TIMESTAMPTZ NOT NULL DEFAULT now(),
    actualizada_en    TIMESTAMPTZ NOT NULL DEFAULT now(),

    -- Una reserva solo puede tener una orden (contrato CrearOrden). Es lo que
    -- hace idempotente a CrearOrden aunque cambie la idempotency_key.
    CONSTRAINT orden_una_por_reserva UNIQUE (reserva_id),

    -- El motivo solo existe en RECHAZADA y el boleto solo en COMPLETADA.
    CONSTRAINT orden_motivo_coherente CHECK ((estado = 'RECHAZADA') = (motivo_rechazo IS NOT NULL)),
    CONSTRAINT orden_boleto_coherente CHECK ((estado = 'COMPLETADA') = (boleto_id IS NOT NULL AND codigo_qr IS NOT NULL))
);

CREATE INDEX idx_orden_comprador ON ordenes.orden (comprador_id, creada_en DESC);
CREATE INDEX idx_orden_evento ON ordenes.orden (evento_id);

-- +goose Down
DROP TABLE ordenes.orden;
