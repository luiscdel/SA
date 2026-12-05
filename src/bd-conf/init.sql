-- =====================================================================
-- Init de Postgres: roles, bases y seeds en un solo archivo.
-- Se ejecuta SOLO la primera vez (volumen vacío), como superusuario,
-- conectado a la base "postgres". Requiere psql >= 15 (\getenv).
-- Las contraseñas y nombres vienen de las variables de entorno del
-- contenedor (definidas en docker-compose.yml desde .env).
-- =====================================================================

-- 1) Leer variables de entorno -----------------------------------------
\getenv kc_db   KC_DB_NAME
\getenv kc_user KC_DB_USERNAME
\getenv kc_pass KC_DB_PASSWORD

\getenv tk_db   TICKET_DB_NAME
\getenv tk_user TICKET_USERNAME
\getenv tk_pass TICKET_PASSWORD

\getenv rp_db   REPORTE_DB_NAME
\getenv rp_user REPORTE_USERNAME
\getenv rp_pass REPORTE_PASSWORD

SELECT concat_ws(', ',
  CASE WHEN NOT :{?kc_db}   THEN 'KC_DB_NAME'           END,
  CASE WHEN NOT :{?kc_user} THEN 'KC_DB_USERNAME'       END,
  CASE WHEN NOT :{?kc_pass} THEN 'KC_DB_PASSWORD'       END,
  CASE WHEN NOT :{?tk_db}   THEN 'TICKETS_DB_NAME'      END,
  CASE WHEN NOT :{?tk_user} THEN 'TICKETS_DB_USER'      END,
  CASE WHEN NOT :{?tk_pass} THEN 'TICKETS_DB_PASSWORD'  END,
  CASE WHEN NOT :{?rp_db}   THEN 'REPORTES_DB_NAME'     END,
  CASE WHEN NOT :{?rp_user} THEN 'REPORTES_DB_USER'     END,
  CASE WHEN NOT :{?rp_pass} THEN 'REPORTES_DB_PASSWORD' END
) AS faltan \gset
SELECT :'faltan' <> '' AS hay_faltantes \gset
\if :hay_faltantes
  \echo 'ERROR: faltan variables de entorno en el contenedor de Postgres:' :faltan
  SELECT 1/0;
\endif


-- 2) Roles (uno por servicio) ------------------------------------------
SELECT format('CREATE ROLE %I LOGIN PASSWORD %L', :'kc_user', :'kc_pass') \gexec
SELECT format('CREATE ROLE %I LOGIN PASSWORD %L', :'tk_user', :'tk_pass') \gexec
SELECT format('CREATE ROLE %I LOGIN PASSWORD %L', :'rp_user', :'rp_pass') \gexec

-- 3) Bases (cada una con su rol como propietario) ----------------------
SELECT format('CREATE DATABASE %I OWNER %I', :'kc_db', :'kc_user') \gexec
SELECT format('CREATE DATABASE %I OWNER %I', :'tk_db', :'tk_user') \gexec
SELECT format('CREATE DATABASE %I OWNER %I', :'rp_db', :'rp_user') \gexec

-- Aislamiento: nadie más puede conectarse a estas bases
--REVOKE ALL ON DATABASE :"kc_db" FROM PUBLIC;
--REVOKE ALL ON DATABASE :"tk_db" FROM PUBLIC;
--REVOKE ALL ON DATABASE :"rp_db" FROM PUBLIC;

-- 4) Seed: tickets (se ejecuta como el rol dueño, así las tablas son suyas)
\connect :tk_db :tk_user

CREATE TABLE eventos (
  id         SERIAL PRIMARY KEY,
  nombre     TEXT NOT NULL,
  fecha_ingreso TIMESTAMPTZ NOT NULL,
  fecha      TIMESTAMPTZ NOT NULL,
  capacidad  INT NOT NULL CHECK (capacidad > 0),
  precio_general INT NOT NULL CHECK (precio_general > 0)
);

INSERT INTO eventos (nombre, fecha_ingreso, fecha, capacidad, precio_general) VALUES
  ('Concierto Demo', now(), now() + interval '30 days', 500, 100),
  ('Festival Demo',  now(), now() + interval '60 days', 2000, 200);

-- 5) Seed: reportes ----------------------------------------------------
\connect :rp_db :rp_user

CREATE TABLE reportes_generados (
  id         SERIAL PRIMARY KEY,
  tipo       TEXT NOT NULL,
  creado_en  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- (Keycloak no necesita seed: crea sus propias tablas al arrancar.)