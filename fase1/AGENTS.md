# AGENTS.md

Guía para agentes de código (y humanos) que trabajan en este repositorio. Resume el contexto, las decisiones ya tomadas y las reglas que no se deben romper. El plan completo está en `plan-ticketera-fase1.md`.

> **Regla de oro:** las decisiones de la sección 2 están cerradas. No las cambies por iniciativa propia. Si crees que una es incorrecta, **detente, explica el problema y propón un ADR en `docs/adr/`** en lugar de implementar una alternativa.

--- 

## 1. Contexto del proyecto

Ticketera (venta de entradas) construida en 3 fases. Esta es la **Fase 1**: un **monolito modular** en **Go**, un solo despliegue, con 5 módulos: `catalogo`, `inventario`, `ordenes`, `pagos`, `notificaciones`.

- **Variante de dominio:** festival por zonas con aforo (no hay asientos individuales; hay cupos por zona).
- **Técnica:** Saga **coreografiada** (sin orquestador).
- **Infraestructura:** PostgreSQL, Kafka (KRaft) con Avro y Schema Registry, Redis, Keycloak, todo con Docker Compose.
- **Fase 2 (futura):** se extraerán módulos como servicios. Por eso las fronteras entre módulos deben ser limpias desde ahora.
- **No se aceptan microservicios en esta fase.**

---

## 2. Decisiones cerradas

| Tema | Decisión |
|---|---|
| Lenguaje | Go |
| Arranque de la Saga | `ReservarAsiento` crea la reserva (vigencia 10 min); luego `CrearOrden` inicia la orden y publica `OrdenCreada` |
| Anti-sobreventa | `UPDATE` atómico condicional + `CHECK` en la base de datos |
| Idempotencia de consumidores | Redis (`SET NX EX`) como capa rápida **y** tabla `eventos_procesados` en Postgres como respaldo, insertada en la misma transacción que el cambio de estado |
| Eventos | Avro + Schema Registry, publicados con patrón **Outbox** |
| Partición Kafka | key = `reserva_id` (eventos de reserva) u `orden_id` (eventos de orden) |
| Entrega Kafka | at-least-once; los consumidores **siempre** son idempotentes |
| Pago tardío tras expiración | Pagos verifica vigencia de la reserva antes de cobrar; el job de expiración es el único que libera por tiempo |
| Datos | Un esquema Postgres por módulo, sin tablas compartidas y sin foreign keys entre esquemas |
| Logs | JSON con `slog`, con `correlation_id` de punta a punta |

---

## 3. Arquitectura hexagonal: reglas obligatorias

Cada módulo en `internal/<modulo>/` tiene `dominio/`, `aplicacion/` y `adaptadores/`.

1. **`dominio/`** solo importa la librería estándar de Go. Sin frameworks, sin SQL, sin Kafka, sin gRPC, sin Redis.
2. **`aplicacion/`** contiene casos de uso y **puertos** (interfaces). Solo importa su propio `dominio/` más `compartido/errores` y `compartido/tx`.
3. **`adaptadores/`** implementa los puertos (`grpc/`, `postgres/`, `kafka/`, `redis/`, etc.) y puede importar librerías externas. **No contiene reglas de negocio.**
4. **Ningún módulo importa a otro módulo** (`internal/ordenes` no importa `internal/inventario`). La comunicación es por gRPC, eventos Avro o una interfaz definida por quien consume.
5. **Solo `cmd/monolito/main.go` conoce todo.** Es la raíz de composición: ahí se instancian adaptadores y se inyectan en los casos de uso.
6. **`compartido/`** es solo infraestructura transversal (config, logger, correlación, auth, outbox, consumidor, tx, errores). **Nunca** lógica de negocio.
7. Un módulo **nunca** lee ni escribe tablas de otro. Las referencias entre módulos son UUID lógicos.

Si una tarea parece requerir violar una de estas reglas, replantea el diseño (evento, puerto o contrato) en lugar de saltarte la regla.

---

## 4. Modelo de dominio

### Inventario (aforo por zona)

- `ZonaAforo`: `capacidad`, `reservados`, `vendidos`. Invariante: `reservados + vendidos <= capacidad`.
- `Reserva`: `ACTIVA → CONFIRMADA | LIBERADA | EXPIRADA`.

### Órdenes

- `PENDIENTE → PAGADA → COMPLETADA`
- `PENDIENTE → RECHAZADA` o `PENDIENTE → CANCELADA`

### Reglas

- El dominio **rechaza transiciones inválidas** (por ejemplo `LIBERADA → CONFIRMADA`). Esto protege contra eventos fuera de orden o repetidos.
- Los efectos de negocio deben ser seguros de repetir: "liberar solo si está `ACTIVA`", "confirmar solo si está `ACTIVA`".

### Anti-sobreventa (única forma permitida)

```sql
UPDATE zona_aforo
SET reservados = reservados + :cantidad, version = version + 1
WHERE zona_id = :zona
  AND (reservados + vendidos + :cantidad) <= capacidad;
-- 1 fila afectada → éxito; 0 → RESOURCE_EXHAUSTED
```

No leas el contador y decidas en memoria (patrón leer-comprobar-escribir). Es la condición de carrera que se está evitando.

---

## 5. Saga coreografiada

No existe orquestador. Cada módulo reacciona a eventos y publica los suyos. **No crees un componente central que dirija el flujo.**

| Evento | Publica | Consume |
|---|---|---|
| `ReservaCreada` | Inventario | Informativo (o Notificaciones) |
| `OrdenCreada` | Órdenes | Pagos |
| `PagoAprobado` | Pagos | Inventario, Órdenes, Notificaciones |
| `PagoRechazado` | Pagos | Inventario, Órdenes |
| `BoletoEmitido` | Notificaciones | Órdenes |
| `ReservaExpirada` | Inventario | Órdenes, Pagos |

**Compensación:** `PagoRechazado` → Inventario pone la reserva en `LIBERADA` y hace `reservados--`.
**Expiración:** `ReservaExpirada` → Órdenes pone la orden en `CANCELADA`.

El estado de una compra vive en la tabla de órdenes; `ConsultarOrden` es la vista de la Saga.

**Pagos simulados:** fallas configurables (`TARJETA_REBOTADA`, `FONDOS_INSUFICIENTES`) con regla determinista (por ejemplo tarjeta terminada en `0000`) para poder demostrarlo en vivo.

---

## 6. Outbox e idempotencia

### Outbox

- El evento se inserta en la tabla `outbox` **en la misma transacción** que el cambio de estado. Nunca publiques a Kafka directamente desde un caso de uso.
- El publicador en segundo plano lee filas sin `publicado_en` con `FOR UPDATE SKIP LOCKED`, serializa con Avro, publica con key y headers (`correlation_id`, `evento_id`) y marca como publicado **después** del ack de Kafka.
- Si Kafka está caído, los eventos se acumulan y salen al volver, con reintentos con backoff. No se pierde nada.

### Consumidores

- Commit de offset **después** de procesar, nunca antes.
- Flujo: verificar Redis → procesar en una transacción que inserte en `eventos_procesados` y aplique el cambio → confirmar offset.
- Si Redis está vacío o caído, el sistema **sigue siendo correcto** usando solo Postgres. Nunca dependas únicamente de Redis para la corrección.
- Mensajes venenosos: reintentos limitados y luego tópico de errores (DLQ simple). No bloquear la partición indefinidamente.

---

## 7. gRPC y autenticación

- 5 RPC: `ListarEventos`, `ObtenerDisponibilidad`, `ReservarAsiento`, `CrearOrden`, `ConsultarOrden`.
- Los adaptadores gRPC solo traducen Protobuf ↔ casos de uso. **Sin lógica de negocio.**
- Orden de interceptores: correlación → logging → autenticación → autorización por rol.
- Roles: `comprador`, `organizador-staff`, `administrador`. Un comprador solo consulta **sus** órdenes (`sub` del token contra `comprador_id`).
- Mapeo de errores (nunca un error genérico):

| Situación | Código gRPC |
|---|---|
| Aforo agotado | `RESOURCE_EXHAUSTED` |
| Reserva expirada o estado inválido | `FAILED_PRECONDITION` |
| Recurso inexistente | `NOT_FOUND` |
| Reintento con misma idempotency key | Devolver el resultado original (o `ALREADY_EXISTS` si se acuerda en ADR) |
| Sin token o token inválido | `UNAUTHENTICATED` |
| Rol insuficiente o recurso ajeno | `PERMISSION_DENIED` |

- Servicio estándar `grpc.health.v1` activo.
- `ReservarAsiento` acepta idempotency key para que un reintento del cliente no duplique la reserva.

---

## 8. Observabilidad

- Logs JSON con campos fijos: `ts`, `nivel`, `modulo`, `correlation_id`, `orden_id` / `reserva_id`, `evento`.
- El `correlation_id` se genera o acepta en el interceptor gRPC, se guarda en la outbox, viaja como header de Kafka y se restaura en el contexto del consumidor. Todo log dentro de un flujo lo incluye.
- Nunca registres tokens JWT, secretos ni datos de tarjeta.

---

## 9. Estructura del repositorio

```
cmd/monolito/main.go          raíz de composición
proto/ticketera/v1/           contratos Protobuf (buf)
schemas/avro/                 6 esquemas .avsc
internal/<modulo>/{dominio,aplicacion,adaptadores}
internal/compartido/          infraestructura transversal
migrations/<modulo>/          migraciones por esquema
deploy/                       keycloak, kafka, schema-registry, postgres
scripts/                      carga_concurrente, caos, tokens
test/{integracion,e2e}/
docs/{adr,diagramas}/ + troubleshooting.md
```

Si creas un archivo, colócalo en el lugar que corresponde a esta estructura. No inventes carpetas de primer nivel sin justificarlo.

---

## 10. Flujo de trabajo para agentes

1. **Identifica el bloque** del plan al que pertenece la tarea (Bloques 0 a 12) y verifica que sus dependencias estén cumplidas.
2. **Contratos primero.** Si la tarea cambia un `.proto` o un `.avsc`, actualiza el contrato antes que el código y respeta la compatibilidad de Schema Registry. Un cambio de evento afecta a todos sus consumidores.
3. **Escribe primero la prueba del dominio** cuando agregues o cambies reglas o transiciones.
4. **Cambios pequeños y verificables.** Un cambio, una intención. No mezcles refactor con funcionalidad.
5. **Migraciones.** Nunca edites una migración ya aplicada; crea una nueva. Cada módulo migra solo su esquema.
6. **Antes de dar algo por terminado**, ejecuta el linter de arquitectura, las pruebas relevantes y, si tocaste concurrencia, el script de carga.
7. **Documenta decisiones** nuevas en `docs/adr/` (una página, con contexto, decisión y consecuencias).

### Prioridad de bloques (si hay que elegir)

🔴 Críticos: 0, 1, 2, 3, 4, 6, 7, 11 · 🟠 Altos: 5, 8, 10, 12 · 🟡 Medio: 9 (notificaciones y QR).

El **Bloque 4 (concurrencia y expiración)** debe estar sólido antes de avanzar a la Saga. El **Bloque 6 (outbox)** debe empezarse en cuanto Inventario tenga una tabla funcionando.

---

## 11. Comandos

Los objetivos del `Makefile` están **planificados** (Bloque 1); verifica que existan antes de usarlos y créalos si faltan.

| Comando | Propósito |
|---|---|
| `docker compose up` | Levanta todo el sistema (debe funcionar con un solo comando) |
| `docker compose down -v && docker compose up` | Prueba desde cero (obligatoria antes de dar algo por listo) |
| `make lint` | Linter de arquitectura (`depguard` / `go-arch-lint`) |
| `make test` | Pruebas unitarias |
| `make test-carga` | Script de 200 solicitudes concurrentes |
| `make reset` | Reinicia el entorno limpio |

---

## 12. Definición de "terminado"

Una tarea no está terminada hasta que:

- [ ] Compila y el linter de arquitectura pasa.
- [ ] Hay pruebas de dominio para la regla tocada, y de integración si toca Postgres, Kafka o Redis.
- [ ] Si toca inventario o reservas: el script de carga pasa de forma repetible (20 corridas seguidas), con capacidad 1 → 1 éxito y capacidad N → N éxitos.
- [ ] Si consume eventos: es idempotente, también con Redis vaciado.
- [ ] Si publica eventos: usa outbox en la misma transacción y el esquema Avro está registrado.
- [ ] Los logs incluyen `correlation_id`.
- [ ] `docker compose down -v && docker compose up` sigue funcionando desde cero.
- [ ] Las decisiones nuevas están en un ADR.

---

## 13. Prohibido

- Microservicios, o cualquier despliegue separado del monolito.
- Que un módulo importe o consulte datos de otro.
- Foreign keys entre esquemas de distintos módulos.
- Un orquestador central para la Saga.
- Publicar a Kafka fuera del patrón Outbox.
- Confirmar offsets antes de procesar.
- Idempotencia que dependa solo de Redis.
- Controlar el aforo leyendo el contador en memoria y decidiendo después.
- Lógica de negocio en adaptadores gRPC, Kafka o Postgres.
- Frameworks o infraestructura dentro de `dominio/`.
- Credenciales o secretos en el código (usa `.env`, con `.env.example` versionado).
- Responder errores genéricos (500) donde existe un código gRPC específico.
- Cambiar una decisión de la sección 2 sin ADR.

---

## 14. Cuándo detenerte y preguntar

Detente y consulta al equipo (no improvises) si:

- Un requisito contradice una decisión cerrada o una regla de arquitectura.
- Necesitas cambiar un evento Avro de forma incompatible.
- Una prueba de concurrencia falla de forma intermitente (no la silencies ni reintentes hasta que pase; es un bug real).
- Hay que decidir el comportamiento de un caso no cubierto (por ejemplo pago aprobado sobre reserva ya expirada, si difiere de la decisión cerrada).
- Una tarea exige tocar el módulo de otra persona de forma significativa.

---

## 15. Troubleshooting en vivo (contexto para calificación)

El auxiliar puede: detener Kafka con órdenes en curso, vaciar Redis, cambiar la configuración de Keycloak o lanzar una ráfaga sobre la misma zona. El código debe comportarse así:

| Falla | Comportamiento esperado |
|---|---|
| Kafka detenido | El outbox acumula; al volver Kafka se publica todo, sin pérdida ni duplicados |
| Redis vaciado | Los consumidores siguen correctos gracias a `eventos_procesados` |
| Keycloak cambiado | Errores claros `UNAUTHENTICATED` / `PERMISSION_DENIED`, localizables en logs |
| Ráfaga sobre una zona | Solo caben los cupos disponibles; el resto recibe `RESOURCE_EXHAUSTED`, nunca un 500 |

Mantén `docs/troubleshooting.md` actualizado con síntoma, dónde mirar en los logs y cómo corregir.
