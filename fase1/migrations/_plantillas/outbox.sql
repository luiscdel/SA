-- Plantilla de la tabla outbox (ADR-0020).
--
-- Copiar a migrations/<modulo>/ y reemplazar <esquema> por el esquema del
-- módulo (catalogo, inventario, ordenes, pagos o notificaciones).
--
-- El payload se guarda como JSONB y el publicador lo serializa a Avro fuera de
-- la transacción de negocio.

CREATE TABLE <esquema>.outbox (
    seq            BIGSERIAL PRIMARY KEY,
    id             UUID NOT NULL UNIQUE,
    tipo_evento    TEXT NOT NULL,
    topico         TEXT NOT NULL,
    clave          TEXT NOT NULL,
    payload        JSONB NOT NULL,
    correlation_id TEXT,
    creado_en      TIMESTAMPTZ NOT NULL DEFAULT now(),
    publicado_en   TIMESTAMPTZ,
    intentos       INT NOT NULL DEFAULT 0,
    ultimo_error   TEXT
);

-- Lectura del publicador: solo filas pendientes, en orden de seq.
CREATE INDEX outbox_pendientes
    ON <esquema>.outbox (seq)
    WHERE publicado_en IS NULL;
