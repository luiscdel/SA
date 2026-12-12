-- +goose Up
-- Capacidades de la semilla. Mismos zona_id y evento_id que migrations/catalogo/00002_semilla.sql.
-- Las zonas "Palco único" tienen capacidad 1: son las de la prueba de 200 solicitudes.

INSERT INTO inventario.zona_aforo (zona_id, evento_id, nombre, capacidad) VALUES
 ('b0000000-0000-4000-8000-000000000011', 'a0000000-0000-4000-8000-000000000001', 'General',     500),
 ('b0000000-0000-4000-8000-000000000012', 'a0000000-0000-4000-8000-000000000001', 'VIP',         100),
 ('b0000000-0000-4000-8000-000000000013', 'a0000000-0000-4000-8000-000000000001', 'Palco único',   1),
 ('b0000000-0000-4000-8000-000000000021', 'a0000000-0000-4000-8000-000000000002', 'General',     400),
 ('b0000000-0000-4000-8000-000000000022', 'a0000000-0000-4000-8000-000000000002', 'VIP',          80),
 ('b0000000-0000-4000-8000-000000000023', 'a0000000-0000-4000-8000-000000000002', 'Palco único',   1);

-- +goose Down
DELETE FROM inventario.reserva;
DELETE FROM inventario.zona_aforo;
