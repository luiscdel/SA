# Plan de desarrollo: Ticketera Fase 1

**Stack:** Go · Monolito modular · Arquitectura hexagonal
**Variante de dominio:** Festival por zonas con aforo
**Técnica:** Saga coreografiada
**Equipo:** 3 integrantes (A = Plataforma, B = Aplicación, C = Operación)

---

## 0. Supuestos de diseño

Estos supuestos hacen el plan concreto. Se pueden cambiar si el auxiliar indica otra cosa, pero hay que documentarlo en un ADR.

- La Saga arranca con `CrearOrden`: el comprador primero reserva con `ReservarAsiento` (vigencia de 10 min) y luego llama `CrearOrden`.
- Anti-sobreventa con **UPDATE atómico condicional** más un `CHECK` en la base de datos.
- Idempotencia doble: **Redis** (rápido) y tabla **`eventos_procesados`** en PostgreSQL (respaldo).
- Cada bloque tiene un responsable y un apoyo, para que nadie sea el único que entiende una capa. En la calificación cualquiera responde por cualquier capa.

### Leyenda de prioridades

| Icono | Prioridad | Significado |
|---|---|---|
| 🔴 | Crítica | Sin esto no hay proyecto o se pierde la calificación |
| 🟠 | Alta | Requisito explícito del enunciado |
| 🟡 | Media | Suma, pero se puede simplificar |
| 🟢 | Baja | Pulido |

---

## 1. Resumen de bloques

| #   | Bloque                                 | Prioridad | Responsable | Apoyo | Depende de |
| --- | -------------------------------------- | --------- | ----------- | ----- | ---------- |
| 0   | Decisiones y contratos                 | 🔴        | Todos       | —     | —          |
| 1   | Plataforma y Docker Compose            | 🔴        | A           | C     | 0          |
| 2   | Esqueleto hexagonal y compartido       | 🔴        | B           | A     | 0          |
| 3   | Catálogo e Inventario con aforo        | 🔴        | B           | C     | 1, 2       |
| 4   | Concurrencia y expiración              | 🔴        | B           | C     | 3          |
| 5   | API gRPC y autenticación               | 🟠        | C           | B     | 0, 2       |
| 6   | Outbox y mensajería Avro               | 🔴        | C           | A     | 1, 3       |
| 7   | Saga coreografiada (Órdenes, Pagos)    | 🔴        | B           | C     | 4, 6       |
| 8   | Idempotencia de consumidores           | 🟠        | A           | C     | 6          |
| 9   | Notificaciones y boleto QR             | 🟡        | B           | A     | 7          |
| 10  | Observabilidad y correlación           | 🟠        | A           | C     | 5, 6       |
| 11  | Pruebas y caos                         | 🔴        | C           | Todos | 4, 7, 8    |
| 12  | Documentación y ensayo de calificación | 🟠        | Todos       | —     | Todos      |

---

## 2. Detalle de bloques

### Bloque 0: Decisiones y contratos 🔴

**Responsable:** todos juntos, el primer día.
**Entregable:** `docs/adr/` y contratos versionados.

- Escribir ADRs cortos (una página cada uno): arranque de la Saga, estrategia anti-sobreventa, idempotencia, estados válidos de Reserva y Orden, política de reintentos del outbox.
- Definir los **6 esquemas Avro**: `ReservaCreada`, `OrdenCreada`, `PagoAprobado`, `PagoRechazado`, `BoletoEmitido`, `ReservaExpirada`. Todos llevan `evento_id`, `correlation_id`, `ocurrido_en` y el id del agregado.
- Definir los **5 RPC en Protobuf**: `ListarEventos`, `ObtenerDisponibilidad`, `ReservarAsiento`, `CrearOrden`, `ConsultarOrden`, con los códigos de error esperados (`RESOURCE_EXHAUSTED` para aforo agotado, `FAILED_PRECONDITION` para reserva expirada, etc.).
- Definir las **máquinas de estado**:
  - Reserva: `ACTIVA → CONFIRMADA | LIBERADA | EXPIRADA`
  - Orden: `PENDIENTE → PAGADA → COMPLETADA`, o `PENDIENTE → RECHAZADA | CANCELADA`
- Convención de nombres de tópicos (`inventario.reserva-creada`, etc.) y clave de partición (`reserva_id`, o `orden_id` en los eventos de orden).

**Criterio de cierre:** los tres pueden trabajar en paralelo sin preguntarse "¿qué trae este evento?".

---

### Bloque 1: Plataforma y Docker Compose 🔴

**Responsable:** A · **Apoyo:** C

**Tareas**

1. `docker-compose.yml` con: monolito, PostgreSQL, Kafka KRaft, Schema Registry, Redis y Keycloak.
2. Healthchecks en cada servicio y `depends_on: condition: service_healthy`.
3. Dockerfile multi-stage del monolito (builder de Go y luego `distroless`).
4. Contenedores de inicialización (`init`):
   - creación de los 6 tópicos con particiones definidas;
   - registro de los esquemas Avro en Schema Registry;
   - creación de los esquemas de Postgres (`catalogo`, `inventario`, `ordenes`, `pagos`, `notificaciones`).
5. Importación automática del realm de Keycloak.
6. `.env.example` y un `Makefile` (`make up`, `make down`, `make reset`, `make test-carga`).

**Entregable:** `docker compose up` desde cero deja todo sano y con tópicos creados.

**Riesgos:** Kafka KRaft tarda en estar listo y Keycloak es lento en el primer arranque, así que los healthchecks necesitan un `start_period` generoso.

---

### Bloque 2: Esqueleto hexagonal y compartido 🔴

**Responsable:** B · **Apoyo:** A

**Tareas**

1. Estructura de paquetes de los 5 módulos con `dominio/`, `aplicacion/` y `adaptadores/`.
2. Paquete `compartido/`: configuración, logger `slog` JSON, utilidades de correlación, manejo de errores de dominio, tipos de transacción.
3. `cmd/monolito/main.go` como **raíz de composición**: único lugar donde se instancian adaptadores y se inyectan en los casos de uso.
4. Linter de arquitectura (`depguard` o `go-arch-lint`) en CI o `make lint`, con las reglas:
   - el dominio no importa infraestructura ni frameworks;
   - ningún módulo importa paquetes de otro módulo (solo contratos y eventos).
5. Generación de código Protobuf con `buf` y de structs Avro.

**Entregable:** el monolito arranca vacío, sano y con el linter en verde.

---

### Bloque 3: Catálogo e Inventario con aforo 🔴

**Responsable:** B · **Apoyo:** C

**Catálogo**

- Entidades: `Evento`, `Lugar`, `Fecha`, `PrecioZona`.
- Casos de uso: listar eventos, obtener detalle y precios por zona.
- Datos semilla: al menos 2 eventos, 3 zonas por evento y una zona de capacidad 1 para las pruebas.

**Inventario**

- Agregado `ZonaAforo` (capacidad, reservados, vendidos) y entidad `Reserva` con su máquina de estados.
- Casos de uso: `ReservarCupo`, `ConfirmarReserva`, `LiberarReserva`, `ObtenerDisponibilidad`.
- Migraciones con `CHECK (reservados + vendidos <= capacidad)`.
- Idempotency key en `ReservarAsiento` para que un reintento del cliente no duplique la reserva.
- El dominio rechaza transiciones inválidas, por ejemplo `LIBERADA → CONFIRMADA`.

**Entregable:** reservar y consultar disponibilidad funcionan (probado a nivel de caso de uso).

---

### Bloque 4: Concurrencia y expiración 🔴

**Responsable:** B · **Apoyo:** C

**Tareas**

1. UPDATE atómico condicional dentro de la transacción de reserva.
2. Job de expiración cada 30 a 60 s con `FOR UPDATE SKIP LOCKED`, en una sola transacción:
   - marca la reserva `EXPIRADA`,
   - decrementa `reservados`,
   - escribe `ReservaExpirada` en el outbox.
3. TTL configurable por variable de entorno (10 min por defecto, 20 s en pruebas).
4. Script `scripts/carga_concurrente`: 200 goroutines contra la misma zona.
   - Caso 1: capacidad 1, exactamente 1 éxito.
   - Caso 2: capacidad N, exactamente N éxitos y `reservados = N`.
   - Los perdedores reciben `RESOURCE_EXHAUSTED`, nunca un 500.

**Entregable:** el script pasa de forma repetible (ejecutarlo 20 veces seguidas).

> Es lo primero que probará el auxiliar. No avancen sin esto sólido.

---

### Bloque 5: API gRPC y autenticación 🟠

**Responsable:** C · **Apoyo:** B

**Tareas**

1. Servidor gRPC con los 5 RPC; los adaptadores traducen entre Protobuf y casos de uso, sin lógica de negocio.
2. Interceptores, en este orden: correlación → logging → autenticación → autorización por rol.
3. Validación del JWT de Keycloak (OIDC, JWKS en caché) y matriz de roles:
   - `comprador`: listar, ver disponibilidad, reservar, crear y consultar sus órdenes.
   - `organizador-staff`: consultar órdenes de su evento.
   - `administrador`: todo.
4. Servicio `grpc.health.v1` y mapeo correcto de errores de dominio a códigos gRPC.
5. Comprobación de propiedad: un comprador solo consulta **sus** órdenes (`sub` del token contra `comprador_id`).

**Entregable:** colección de llamadas `grpcurl` o `ghz` documentada, con tokens de cada rol.

**Cuidado:** los mensajes de error deben ser claros (`UNAUTHENTICATED` vs `PERMISSION_DENIED`) para facilitar el troubleshooting de Keycloak.

---

### Bloque 6: Outbox y mensajería Avro 🔴

**Responsable:** C · **Apoyo:** A

**Tareas**

1. Tabla `outbox` en cada esquema (o un componente genérico en `compartido/` parametrizado por esquema).
2. Puerto `PublicadorEventos` en la capa de aplicación, con una implementación que **solo inserta en la outbox dentro de la transacción en curso**.
3. Publicador en segundo plano:
   - lee filas sin `publicado_en` en orden, con `FOR UPDATE SKIP LOCKED`;
   - serializa con Avro y Schema Registry;
   - publica con key de partición y headers (`correlation_id`, `evento_id`);
   - marca como publicado tras el ack de Kafka;
   - reintenta con backoff si Kafka está caído, sin perder nada.
4. Adaptador de consumidor Kafka: grupo por módulo, commit de offset **después** de procesar, deserialización Avro y manejo de mensajes venenosos (reintentos y luego tópico de errores / DLQ simple).

**Entregable:** un evento escrito en la outbox aparece en Kafka; con Kafka detenido se acumulan y salen al volver.

---

### Bloque 7: Saga coreografiada 🔴

**Responsable:** B · **Apoyo:** C

**Reacciones por módulo (sin orquestador)**

| Módulo | Consume | Acción | Publica |
|---|---|---|---|
| Inventario | (gRPC `ReservarAsiento`) | Reserva cupo | `ReservaCreada` |
| Órdenes | (gRPC `CrearOrden`) | Valida reserva vigente y crea orden `PENDIENTE` | `OrdenCreada` |
| Pagos | `OrdenCreada` | Cobro simulado | `PagoAprobado` / `PagoRechazado` |
| Inventario | `PagoAprobado` | Reserva a `CONFIRMADA`, `reservados--`, `vendidos++` | — |
| Inventario | `PagoRechazado` | **Compensación:** reserva `LIBERADA`, `reservados--` | — |
| Órdenes | `PagoAprobado` / `PagoRechazado` | Orden a `PAGADA` / `RECHAZADA` | — |
| Notificaciones | `PagoAprobado` | Genera boleto | `BoletoEmitido` |
| Órdenes | `BoletoEmitido` | Orden a `COMPLETADA` | — |
| Órdenes | `ReservaExpirada` | Orden a `CANCELADA` | — |

**Pagos simulados:** configuración por variable de entorno o por campo de la solicitud para forzar `TARJETA_REBOTADA` o `FONDOS_INSUFICIENTES`, con una regla determinista (por ejemplo, tarjeta terminada en `0000`) para poder demostrarlo en vivo.

**Decisión a documentar:** qué pasa con un `PagoAprobado` que llega después de que la reserva expiró. Recomendado: Pagos verifica la vigencia antes de cobrar y el job de expiración es el único que libera.

**Entregable:** flujo feliz y flujo de compensación funcionando de punta a punta, y `ConsultarOrden` mostrando cada estado.

---

### Bloque 8: Idempotencia de consumidores 🟠

**Responsable:** A · **Apoyo:** C

**Tareas**

1. Middleware de consumo reutilizable:
   - consulta rápida en Redis (`SET NX EX`);
   - tabla `eventos_procesados(consumidor, evento_id)` en Postgres, insertada **en la misma transacción** que el cambio de estado.
2. Efectos de negocio seguros de repetir (transiciones condicionales: "liberar solo si está `ACTIVA`").
3. Comportamiento si Redis está vacío o caído: se degrada a Postgres, sin errores ni duplicados.

**Entregable:** reenviar 10 veces el mismo evento produce un solo efecto, también con Redis vaciado.

---

### Bloque 9: Notificaciones y boleto QR 🟡

**Responsable:** B · **Apoyo:** A

- Genera el boleto con código QR (por ejemplo `skip2/go-qrcode`), con contenido firmado o un identificador verificable (`boleto_id`, `orden_id`).
- Registra el boleto en el esquema `notificaciones` y publica `BoletoEmitido`.
- Entrega simulada (log o archivo); no hace falta correo real.
- Idempotente: el mismo `PagoAprobado` no emite dos boletos (restricción única por `orden_id`).

---

### Bloque 10: Observabilidad y correlación 🟠

**Responsable:** A · **Apoyo:** C

1. Logs JSON con campos fijos: `ts`, `nivel`, `modulo`, `correlation_id`, `orden_id` / `reserva_id`, `evento`.
2. El `correlation_id` se genera (o se acepta) en el interceptor gRPC, se guarda en la outbox y se envía como header de Kafka. Los consumidores lo restauran en el contexto antes de procesar.
3. Prueba de que buscando un solo id en los logs se ve toda la compra, desde gRPC hasta `BoletoEmitido`.
4. Health check gRPC; opcionalmente que verifique Postgres, Redis y Kafka.

---

### Bloque 11: Pruebas y caos 🔴

**Responsable:** C · **Apoyo:** todos

| Tipo | Qué cubre |
|---|---|
| Unitarias de dominio | Transiciones de estado y reglas de aforo, sin infraestructura |
| Integración (`testcontainers`) | Repositorios, outbox, consumidor idempotente |
| Carga | 200 solicitudes concurrentes (capacidad 1 y N) |
| Extremo a extremo | Flujo feliz, rechazo con compensación, expiración |
| **Caos (guion del auxiliar)** | Kafka detenido con órdenes en curso, Redis vaciado, cambio en Keycloak, ráfaga sobre la misma zona |

Cada prueba de caos tiene una **hoja de diagnóstico**: síntoma, dónde mirar en los logs y cómo corregir.

| Falla | Qué debería pasar | Qué verificar |
|---|---|---|
| Detener Kafka con órdenes en curso | El outbox acumula eventos y los publica al volver Kafka | Que no se pierdan ni se dupliquen eventos |
| Vaciar Redis | Los consumidores siguen funcionando | Que la idempotencia no dependa solo de Redis |
| Cambiar la config de Keycloak | Rechazos claros (`UNAUTHENTICATED` / `PERMISSION_DENIED`) | Que sepan localizar el problema en los logs |
| Ráfaga sobre la misma zona | Solo caben los cupos disponibles | Que el resto reciba un error limpio, no un 500 |

---

### Bloque 12: Documentación y ensayo de calificación 🟠

**Responsable:** todos

- `README` con: arranque en un comando, usuarios y roles de prueba, cómo correr el script de carga.
- Diagrama de la Saga (flujo feliz y compensación) y de las capas hexagonales.
- Ensayo de calificación: cada uno explica la capa de otro, al menos dos sesiones con el guion de caos.
- Prueba final en una **máquina limpia**: `docker compose down -v && docker compose up`.

---

## 3. Cronograma sugerido (por etapas)

| Etapa | Bloques | Hito |
|---|---|---|
| **1. Cimientos** | 0, 1, 2 | Compose levanta todo y el monolito arranca sano |
| **2. Núcleo** | 3, 4, 5 | Reservar por gRPC con auth y cero sobreventa demostrable |
| **3. Eventos y Saga** | 6, 7, 8 | Compra completa con compensación e idempotencia |
| **4. Cierre** | 9, 10, 11 | Boleto QR, logs correlacionados y suite de pruebas |
| **5. Ensayo** | 12 | Dos simulacros completos en máquina limpia |

**Regla práctica:** el Bloque 6 (outbox) y el 7 (Saga) son los más riesgosos. Empiecen el 6 en cuanto el 3 tenga una tabla funcionando; no lo dejen para el final.

---

## 4. Estructura de carpetas recomendada

```
ticketera/
├── cmd/
│   └── monolito/
│       └── main.go                    # raíz de composición (cableado de todo)
│
├── proto/
│   ├── buf.yaml
│   ├── buf.gen.yaml
│   └── ticketera/v1/
│       └── ticketera.proto            # los 5 RPC
│
├── schemas/
│   └── avro/
│       ├── reserva_creada.avsc
│       ├── orden_creada.avsc
│       ├── pago_aprobado.avsc
│       ├── pago_rechazado.avsc
│       ├── boleto_emitido.avsc
│       └── reserva_expirada.avsc
│
├── internal/
│   ├── catalogo/
│   │   ├── dominio/                   # Evento, Lugar, PrecioZona
│   │   ├── aplicacion/                # casos de uso + puertos
│   │   └── adaptadores/
│   │       ├── grpc/
│   │       └── postgres/
│   │
│   ├── inventario/
│   │   ├── dominio/                   # ZonaAforo, Reserva, estados
│   │   ├── aplicacion/                # ReservarCupo, Confirmar, Liberar, Expirar
│   │   └── adaptadores/
│   │       ├── grpc/
│   │       ├── postgres/              # repos, UPDATE atómico, outbox
│   │       ├── kafka/                 # consumidores: PagoAprobado, PagoRechazado
│   │       ├── redis/
│   │       └── jobs/                  # expiración de reservas
│   │
│   ├── ordenes/
│   │   ├── dominio/                   # Orden, estados
│   │   ├── aplicacion/                # CrearOrden, ConsultarOrden, reacciones a eventos
│   │   └── adaptadores/
│   │       ├── grpc/
│   │       ├── postgres/
│   │       ├── kafka/
│   │       └── redis/
│   │
│   ├── pagos/
│   │   ├── dominio/                   # Pago, motivos de rechazo
│   │   ├── aplicacion/                # ProcesarPago
│   │   └── adaptadores/
│   │       ├── simulador/             # pasarela simulada con fallas configurables
│   │       ├── postgres/
│   │       ├── kafka/
│   │       └── redis/
│   │
│   ├── notificaciones/
│   │   ├── dominio/                   # Boleto
│   │   ├── aplicacion/                # EmitirBoleto
│   │   └── adaptadores/
│   │       ├── qr/
│   │       ├── postgres/
│   │       ├── kafka/
│   │       └── redis/
│   │
│   └── compartido/                    # SOLO infraestructura transversal, nunca lógica de negocio
│       ├── config/
│       ├── logger/                    # slog JSON
│       ├── correlacion/               # contexto, metadata gRPC, headers Kafka
│       ├── auth/                      # interceptor JWT / roles
│       ├── outbox/                    # publicador genérico
│       ├── consumidor/                # middleware de idempotencia, reintentos, DLQ
│       ├── tx/                        # manejo de transacciones
│       └── errores/                   # errores de dominio → códigos gRPC
│
├── gen/                               # código generado (proto, avro); decidir si se versiona
│
├── migrations/
│   ├── catalogo/
│   ├── inventario/
│   ├── ordenes/
│   ├── pagos/
│   └── notificaciones/
│
├── deploy/
│   ├── keycloak/realm.json
│   ├── kafka/crear-topicos.sh
│   ├── schema-registry/registrar-esquemas.sh
│   └── postgres/init.sql              # crea los 5 esquemas
│
├── scripts/
│   ├── carga_concurrente/             # los 200 clientes simultáneos
│   │   └── main.go
│   ├── caos/                          # detener Kafka, vaciar Redis, etc.
│   └── tokens.sh                      # obtener JWT de cada rol
│
├── test/
│   ├── integracion/                   # testcontainers
│   └── e2e/                           # flujo feliz, compensación, expiración
│
├── docs/
│   ├── adr/                           # decisiones de arquitectura
│   ├── diagramas/                     # Saga, capas
│   └── troubleshooting.md             # hoja de diagnóstico del caos
│
├── Dockerfile
├── docker-compose.yml
├── .env.example
├── .golangci.yml                      # incluye depguard / reglas de arquitectura
├── Makefile
├── go.mod
└── README.md
```

### Reglas de dependencia que debe vigilar el linter

- `dominio/` no importa nada fuera de la librería estándar.
- `aplicacion/` solo importa su propio `dominio/` (y `compartido/errores`, `compartido/tx`).
- `adaptadores/` pueden importar `aplicacion/` y librerías externas.
- Ningún `internal/<modulo>/` importa otro `internal/<modulo>/`. La comunicación es por gRPC, eventos Avro o, dentro del monolito, por una interfaz definida por el consumidor.
- Solo `cmd/monolito` conoce a todos.

---

## 5. Referencia técnica clave

### 5.1 Modelo de datos del Inventario (esquema `inventario`)

```sql
-- Zonas con aforo
CREATE TABLE zona_aforo (
  zona_id        UUID PRIMARY KEY,
  evento_id      UUID NOT NULL,        -- referencia lógica, NO foreign key al esquema catalogo
  nombre         TEXT NOT NULL,
  capacidad      INT  NOT NULL CHECK (capacidad >= 0),
  reservados     INT  NOT NULL DEFAULT 0 CHECK (reservados >= 0),
  vendidos       INT  NOT NULL DEFAULT 0 CHECK (vendidos >= 0),
  version        BIGINT NOT NULL DEFAULT 0,
  CONSTRAINT aforo_no_excedido CHECK (reservados + vendidos <= capacidad)
);

-- Reservas temporales (10 minutos)
CREATE TABLE reserva (
  reserva_id      UUID PRIMARY KEY,
  zona_id         UUID NOT NULL REFERENCES zona_aforo(zona_id),
  comprador_id    TEXT NOT NULL,        -- sub del token de Keycloak
  cantidad        INT  NOT NULL CHECK (cantidad > 0),
  estado          TEXT NOT NULL,        -- ACTIVA, CONFIRMADA, EXPIRADA, LIBERADA
  expira_en       TIMESTAMPTZ NOT NULL,
  creada_en       TIMESTAMPTZ NOT NULL DEFAULT now(),
  idempotency_key TEXT UNIQUE
);
CREATE INDEX idx_reserva_expiracion ON reserva(expira_en) WHERE estado = 'ACTIVA';

-- Outbox
CREATE TABLE outbox (
  id             UUID PRIMARY KEY,
  tipo_evento    TEXT NOT NULL,
  agregado_id    TEXT NOT NULL,
  payload        BYTEA NOT NULL,        -- Avro serializado
  correlation_id TEXT,
  creado_en      TIMESTAMPTZ NOT NULL DEFAULT now(),
  publicado_en   TIMESTAMPTZ
);

-- Idempotencia (respaldo de Redis)
CREATE TABLE eventos_procesados (
  consumidor   TEXT NOT NULL,
  evento_id    UUID NOT NULL,
  procesado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (consumidor, evento_id)
);
```

### 5.2 Anti-sobreventa

```sql
UPDATE zona_aforo
SET reservados = reservados + :cantidad, version = version + 1
WHERE zona_id = :zona
  AND (reservados + vendidos + :cantidad) <= capacidad;
-- filas afectadas = 1 → éxito; 0 → zona agotada (RESOURCE_EXHAUSTED)
```

PostgreSQL bloquea la fila durante el UPDATE, así que las solicitudes concurrentes se serializan y el `WHERE` decide quién cabe. El `CHECK` es una segunda red de seguridad.

### 5.3 Flujo de la Saga

**Flujo feliz**

```
[gRPC ReservarAsiento]
  Inventario: reserva cupo ──► ReservaCreada
[gRPC CrearOrden]
  Órdenes: valida reserva, crea orden PENDIENTE ──► OrdenCreada
  Pagos: consume OrdenCreada ──► cobra ──► PagoAprobado
     ├─► Inventario: reserva CONFIRMADA, reservados--, vendidos++
     ├─► Órdenes: orden PAGADA
     └─► Notificaciones: boleto con QR ──► BoletoEmitido
            └─► Órdenes: orden COMPLETADA
```

**Compensación (pago rechazado)**

```
Pagos: PagoRechazado (TARJETA_REBOTADA | FONDOS_INSUFICIENTES)
  ├─► Inventario: reserva LIBERADA, reservados--
  └─► Órdenes: orden RECHAZADA
```

**Reserva expirada antes de pagar**

```
Inventario: ReservaExpirada
  ├─► Órdenes: orden CANCELADA
  └─► Pagos: descarta cualquier pago en curso
```

### 5.4 Quién publica y quién consume

| Evento | Publica | Consume |
|---|---|---|
| `ReservaCreada` | Inventario | Informativo (o Notificaciones) |
| `OrdenCreada` | Órdenes | Pagos |
| `PagoAprobado` | Pagos | Inventario, Órdenes, Notificaciones |
| `PagoRechazado` | Pagos | Inventario, Órdenes |
| `BoletoEmitido` | Notificaciones | Órdenes |
| `ReservaExpirada` | Inventario | Órdenes, Pagos |

### 5.5 Librerías sugeridas en Go

| Necesidad | Librería |
|---|---|
| gRPC y Protobuf | `google.golang.org/grpc` + `buf` |
| Kafka y Schema Registry | `franz-go` (incluye `sr`) |
| Avro | `hamba/avro` |
| PostgreSQL | `pgx/v5` + `goose` para migraciones |
| Redis | `redis/go-redis` |
| OIDC / JWT | `coreos/go-oidc` |
| Logs | `log/slog` con handler JSON |
| QR | `skip2/go-qrcode` |
| Pruebas de integración | `testcontainers-go` |
| Carga | `ghz` o script propio con goroutines y `sync.WaitGroup` |

---

## 6. Checklist de "listo para calificar"

- [ ] `docker compose down -v && docker compose up` funciona en una máquina limpia
- [ ] Tópicos, esquemas Avro y realm de Keycloak creados automáticamente
- [ ] 5 RPC funcionando con los 3 roles
- [ ] Script de 200 solicitudes: capacidad 1 → 1 éxito; capacidad N → N éxitos
- [ ] Flujo feliz hasta `BoletoEmitido` con QR
- [ ] Pago rechazado libera el cupo (compensación visible en la base)
- [ ] Reserva expira y la orden queda `CANCELADA`
- [ ] Kafka detenido y reiniciado sin pérdida ni duplicados
- [ ] Redis vaciado sin doble efecto
- [ ] Un `correlation_id` rastrea toda la compra en los logs
- [ ] El linter de arquitectura pasa
- [ ] Cada integrante explicó la capa de otro en el ensayo

---

## 7. Riesgos frecuentes a evitar

- **Dejar la Saga y el Outbox para el final.** Son lo más difícil de integrar.
- **Módulos que leen tablas ajenas.** Está prohibido; solo puertos o eventos.
- **Idempotencia solo en Redis.** Si lo vacían, deben seguir siendo correctos.
- **Que alguien sea el único que entiende su capa.** Es el error más caro en la calificación oral.
- **Probar solo en una máquina.** Prueben desde cero en otra computadora antes de la evaluación.
