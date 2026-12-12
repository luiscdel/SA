-- +goose Up
-- Esquema `catalogo` (lo crea deploy/postgres). Sin foreign keys hacia otros esquemas.

CREATE TABLE catalogo.lugar (
    lugar_id UUID PRIMARY KEY,
    nombre   TEXT NOT NULL,
    ciudad   TEXT NOT NULL
);

CREATE TABLE catalogo.evento (
    evento_id UUID PRIMARY KEY,
    nombre    TEXT NOT NULL,
    lugar_id  UUID NOT NULL REFERENCES catalogo.lugar (lugar_id)
);

CREATE TABLE catalogo.fecha (
    fecha_id  BIGSERIAL PRIMARY KEY,
    evento_id UUID NOT NULL REFERENCES catalogo.evento (evento_id),
    inicio    TIMESTAMPTZ NOT NULL,
    fin       TIMESTAMPTZ NOT NULL,
    CONSTRAINT fecha_rango_valido CHECK (fin > inicio)
);
CREATE INDEX idx_fecha_evento ON catalogo.fecha (evento_id, inicio);

-- Precio por cupo de cada zona. La CAPACIDAD no vive aquí: es de Inventario.
CREATE TABLE catalogo.zona_precio (
    zona_id         UUID PRIMARY KEY,
    evento_id       UUID NOT NULL REFERENCES catalogo.evento (evento_id),
    nombre          TEXT NOT NULL,
    precio_centavos BIGINT NOT NULL CHECK (precio_centavos > 0),
    moneda          CHAR(3) NOT NULL DEFAULT 'GTQ'
);
CREATE INDEX idx_zona_precio_evento ON catalogo.zona_precio (evento_id);

-- +goose Down
DROP TABLE catalogo.zona_precio;
DROP TABLE catalogo.fecha;
DROP TABLE catalogo.evento;
DROP TABLE catalogo.lugar;
