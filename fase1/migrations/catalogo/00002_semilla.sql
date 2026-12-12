-- +goose Up
-- Datos semilla: 2 eventos, 3 zonas cada uno (una de capacidad 1 para pruebas de concurrencia).
-- Los UUID DEBEN coincidir con migrations/inventario/00002_semilla.sql y con
-- internal/catalogo/adaptadores/memoria/repositorio.go.

INSERT INTO catalogo.lugar (lugar_id, nombre, ciudad) VALUES
 ('c0000000-0000-4000-8000-000000000001', 'Parque de la Industria', 'Guatemala'),
 ('c0000000-0000-4000-8000-000000000002', 'Anfiteatro de Antigua',  'Antigua Guatemala');

INSERT INTO catalogo.evento (evento_id, nombre, lugar_id) VALUES
 ('a0000000-0000-4000-8000-000000000001', 'Festival Sol de Invierno', 'c0000000-0000-4000-8000-000000000001'),
 ('a0000000-0000-4000-8000-000000000002', 'Festival Luna Nueva',      'c0000000-0000-4000-8000-000000000002');

INSERT INTO catalogo.fecha (evento_id, inicio, fin) VALUES
 ('a0000000-0000-4000-8000-000000000001', '2027-02-12 16:00+00', '2027-02-13 00:00+00'),
 ('a0000000-0000-4000-8000-000000000001', '2027-02-13 16:00+00', '2027-02-14 00:00+00'),
 ('a0000000-0000-4000-8000-000000000002', '2027-02-20 16:00+00', '2027-02-21 00:00+00');

INSERT INTO catalogo.zona_precio (zona_id, evento_id, nombre, precio_centavos, moneda) VALUES
 ('b0000000-0000-4000-8000-000000000011', 'a0000000-0000-4000-8000-000000000001', 'General',     15000, 'GTQ'),
 ('b0000000-0000-4000-8000-000000000012', 'a0000000-0000-4000-8000-000000000001', 'VIP',         45000, 'GTQ'),
 ('b0000000-0000-4000-8000-000000000013', 'a0000000-0000-4000-8000-000000000001', 'Palco único', 90000, 'GTQ'),
 ('b0000000-0000-4000-8000-000000000021', 'a0000000-0000-4000-8000-000000000002', 'General',     12000, 'GTQ'),
 ('b0000000-0000-4000-8000-000000000022', 'a0000000-0000-4000-8000-000000000002', 'VIP',         38000, 'GTQ'),
 ('b0000000-0000-4000-8000-000000000023', 'a0000000-0000-4000-8000-000000000002', 'Palco único', 75000, 'GTQ');

-- +goose Down
DELETE FROM catalogo.zona_precio;
DELETE FROM catalogo.fecha;
DELETE FROM catalogo.evento;
DELETE FROM catalogo.lugar;
