-- +goose Up
-- Esquema `inventario`. Referencias a otros módulos = UUID lógicos, sin FK (ADR-0003).
--
-- Las tablas `outbox` y `eventos_procesados` NO están aquí: salen de la plantilla
-- del Carril A (migrations/_plantillas/) como la migración 00003, para no duplicar
-- su definición.

CREATE TABLE inventario.zona_aforo (
    zona_id    UUID PRIMARY KEY,
    evento_id  UUID NOT NULL,                    -- UUID lógico de catalogo.evento
    nombre     TEXT NOT NULL,
    capacidad  INT  NOT NULL CHECK (capacidad >= 0),
    reservados INT  NOT NULL DEFAULT 0 CHECK (reservados >= 0),
    vendidos   INT  NOT NULL DEFAULT 0 CHECK (vendidos >= 0),
    version    BIGINT NOT NULL DEFAULT 0,
    -- Segunda red de seguridad (ADR-0006): aunque el UPDATE condicional fallara,
    -- la base se niega a sobrevender.
    CONSTRAINT aforo_no_excedido CHECK (reservados + vendidos <= capacidad)
);
CREATE INDEX idx_zona_aforo_evento ON inventario.zona_aforo (evento_id);

CREATE TABLE inventario.reserva (
    reserva_id      UUID PRIMARY KEY,
    zona_id         UUID NOT NULL REFERENCES inventario.zona_aforo (zona_id),
    comprador_id    TEXT NOT NULL,               -- sub del token de Keycloak
    cantidad        INT  NOT NULL CHECK (cantidad > 0),
    estado          TEXT NOT NULL CHECK (estado IN ('ACTIVA', 'CONFIRMADA', 'LIBERADA', 'EXPIRADA')),
    expira_en       TIMESTAMPTZ NOT NULL,
    creada_en       TIMESTAMPTZ NOT NULL DEFAULT now(),
    idempotency_key TEXT NOT NULL CHECK (char_length(idempotency_key) BETWEEN 1 AND 128),
    -- docs/contratos.md §4: la clave es única POR COMPRADOR (el plan decía UNIQUE global).
    CONSTRAINT reserva_clave_por_comprador UNIQUE (comprador_id, idempotency_key)
);

-- Índice parcial para el job de expiración (ADR-0007).
CREATE INDEX idx_reserva_expiracion ON inventario.reserva (expira_en) WHERE estado = 'ACTIVA';
CREATE INDEX idx_reserva_zona ON inventario.reserva (zona_id);

-- +goose Down
DROP TABLE inventario.reserva;
DROP TABLE inventario.zona_aforo;
