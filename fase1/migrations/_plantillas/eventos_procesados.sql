-- Plantilla de la tabla de idempotencia de consumidores.
--
-- Copiar a migrations/<modulo>/ y reemplazar <esquema> por el esquema del
-- módulo (catalogo, inventario, ordenes, pagos o notificaciones).
--
-- El INSERT ... ON CONFLICT DO NOTHING y el cambio de estado del manejador
-- comparten la misma transacción; si el negocio falla, la marca se revierte.

CREATE TABLE <esquema>.eventos_procesados (
    consumidor   TEXT NOT NULL,
    evento_id    UUID NOT NULL,
    procesado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (consumidor, evento_id)
);
