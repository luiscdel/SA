# ADRs: Ticketera Fase 1

Registro de decisiones de arquitectura (ADR) del proyecto. Cada decisión sigue el mismo formato corto: **contexto → decisión → alternativas → consecuencias → cómo verificarla**.

**Cómo usar este archivo:** al crear el repo, divídanlo en `docs/adr/0001-....md`, `0002-....md`, etc. (un archivo por ADR). Si cambian una decisión, no editen el ADR viejo: creen uno nuevo que lo reemplace y marquen el anterior como `Reemplazado por ADR-XXXX`.

**Estados:** `Aceptado` (ya decidido en el plan) · `Propuesto` (necesita confirmación del equipo o del auxiliar).

---

## Índice

| ADR | Título | Estado |
|---|---|---|
| 0001 | Go como lenguaje del monolito | Aceptado |
| 0002 | Monolito modular con arquitectura hexagonal | Aceptado |
| 0003 | Un esquema de PostgreSQL por módulo | Aceptado |
| 0004 | La Saga arranca con `CrearOrden` | Aceptado |
| 0005 | Saga coreografiada con compensación | Aceptado |
| 0006 | Anti-sobreventa con UPDATE atómico condicional | Aceptado |
| 0007 | Reservas temporales y job de expiración | Aceptado |
| 0008 | Máquinas de estado de Reserva y Orden | Aceptado |
| 0009 | Patrón Outbox para publicar eventos | Aceptado |
| 0010 | Idempotencia en dos capas (Redis + PostgreSQL) | Aceptado |
| 0011 | Kafka: tópicos, claves de partición y consumo | Aceptado |
| 0012 | Avro y Schema Registry: contrato y compatibilidad | Aceptado |
| 0013 | Contratos gRPC y mapeo de errores | Aceptado |
| 0014 | Autenticación y autorización con Keycloak | Aceptado |
| 0015 | Correlación y logs estructurados | Aceptado |
| 0016 | Pago tardío tras expiración de la reserva | **Propuesto** |
| 0017 | Datos que cruzan módulos: cómo valida Órdenes y Pagos la reserva | **Propuesto** |
| 0018 | Simulación de fallas en Pagos | Aceptado |
| 0019 | Estrategia de pruebas y ensayo de caos | Aceptado |

---

## Plantilla

```markdown
# ADR-NNNN: Título corto

- **Estado:** Propuesto | Aceptado | Reemplazado por ADR-XXXX
- **Fecha:** AAAA-MM-DD
- **Decidido por:** nombres

## Contexto
Qué problema hay y qué restricciones lo condicionan.

## Decisión
Qué se hace, en una o dos frases claras.

## Alternativas consideradas
Qué otras opciones se evaluaron y por qué se descartaron.

## Consecuencias
Lo bueno, lo malo y lo que queda pendiente.

## Cómo verificarlo
Prueba, comando o comportamiento que demuestra que se cumple.
```

---

## ADR-0001: Go como lenguaje del monolito

- **Estado:** Aceptado

**Contexto.** El enunciado permite .NET Aspire 8, Go, Rust o Spring Boot. El proyecto exige gRPC, Kafka con Avro, Outbox, Redis y PostgreSQL, además de imágenes Docker multi-stage y diagnóstico rápido en vivo durante la calificación. El equipo es de 3 personas con plazo acotado.

**Decisión.** Se usa **Go**.

**Alternativas consideradas.**
- *Rust:* mejor modelado de tipos, pero compilación lenta y mayor fricción con async y lifetimes; riesgo alto de bloqueos en la fase de eventos.
- *Spring Boot / .NET:* ecosistema muy maduro, pero más peso de framework y arranque más lento; solo conviene si el equipo ya los domina.

**Consecuencias.**
- Binario estático, imágenes pequeñas y compilación rápida.
- Más código a mano para Outbox, consumidores e idempotencia (no hay framework que lo dé hecho).
- Librerías base: `grpc-go`, `franz-go`, `hamba/avro`, `pgx/v5`, `go-redis`, `go-oidc`, `slog`.

**Cómo verificarlo.** `docker compose build` del monolito termina en pocos minutos y la imagen final usa `distroless`.

---

## ADR-0002: Monolito modular con arquitectura hexagonal

- **Estado:** Aceptado

**Contexto.** La Fase 1 exige un solo despliegue, sin microservicios, pero la Fase 2 extraerá servicios. Si los módulos están acoplados, extraerlos obligará a reescribir.

**Decisión.** Un solo binario con 5 módulos (`catalogo`, `inventario`, `ordenes`, `pagos`, `notificaciones`). Cada módulo tiene `dominio/`, `aplicacion/` (casos de uso y puertos) y `adaptadores/` (gRPC, Postgres, Kafka, Redis). Reglas de dependencia:
1. `dominio/` solo importa la librería estándar.
2. `aplicacion/` solo importa su propio dominio y `compartido/errores` y `compartido/tx`.
3. Ningún módulo importa a otro.
4. Solo `cmd/monolito` conoce a todos (raíz de composición).
5. `compartido/` contiene únicamente infraestructura transversal, nunca lógica de negocio.

Las reglas se hacen cumplir con un linter (`depguard` o `go-arch-lint`) dentro de `make lint`.

**Alternativas consideradas.**
- *Capas clásicas (controlador, servicio, repositorio):* más simple, pero el dominio termina acoplado a la persistencia.
- *Microservicios desde ya:* prohibido en esta fase.

**Consecuencias.**
- Se puede probar el dominio sin infraestructura.
- Más interfaces y archivos de los que parecería necesario; es el costo de poder extraer servicios después.

**Cómo verificarlo.** `make lint` falla si, por ejemplo, `ordenes` importa algo de `inventario`.

---

## ADR-0003: Un esquema de PostgreSQL por módulo

- **Estado:** Aceptado

**Contexto.** El enunciado pide datos separados: los módulos no comparten tablas y solo se comunican por puertos o eventos.

**Decisión.** Una sola instancia de PostgreSQL con un esquema por módulo (`catalogo`, `inventario`, `ordenes`, `pagos`, `notificaciones`). Sin foreign keys entre esquemas: las referencias entre módulos son UUID lógicos. Cada módulo tiene sus propias migraciones y sus propias tablas `outbox` y `eventos_procesados`.

**Alternativas consideradas.**
- *Una base de datos por módulo:* aislamiento total, pero más contenedores y más lentitud de arranque sin ganancia real en esta fase.
- *Esquema único compartido:* viola el enunciado.

**Consecuencias.**
- Extraer un módulo en la Fase 2 significa mover su esquema.
- No hay joins entre módulos; si una vista necesita datos de otro, se obtiene por puerto o se guarda una copia mínima alimentada por eventos.
- El usuario de base de datos de cada módulo debería tener permisos solo sobre su esquema (recomendado, no obligatorio).

**Cómo verificarlo.** Buscar en el código cualquier consulta que cite un esquema ajeno: no debe haber ninguna.

---

## ADR-0004: La Saga arranca con `CrearOrden`

- **Estado:** Aceptado
- **Nota:** confirmar con el auxiliar si el enunciado espera otro arranque.

**Contexto.** El contrato gRPC separa `ReservarAsiento` y `CrearOrden`. El flujo podría arrancar con `ReservaCreada` (Órdenes crea la orden al consumir el evento) o con `CrearOrden` (el comprador llama explícitamente).

**Decisión.**
1. `ReservarAsiento` crea la reserva (vigencia 10 min) y publica `ReservaCreada`.
2. `CrearOrden` recibe una reserva vigente, crea la orden `PENDIENTE` y publica `OrdenCreada`.
3. `ReservaCreada` es un evento informativo; ningún paso crítico de la Saga depende de él.

**Alternativas consideradas.**
- *Órdenes consume `ReservaCreada` y crea la orden sola:* el comprador no controla cuándo compra y se crean órdenes que nadie pidió.

**Consecuencias.**
- Respeta los dos RPC separados del enunciado.
- Hay una ventana de hasta 10 minutos entre reservar y ordenar; la expiración la cubre (ADR-0007).
- `CrearOrden` debe validar que la reserva existe, pertenece al comprador y sigue vigente (ver ADR-0017).

**Cómo verificarlo.** Prueba e2e: reservar, crear orden, ver `OrdenCreada` en Kafka. Prueba negativa: `CrearOrden` sobre una reserva expirada devuelve `FAILED_PRECONDITION`.

---

## ADR-0005: Saga coreografiada con compensación

- **Estado:** Aceptado

**Contexto.** La técnica asignada es Saga coreografiada: no hay orquestador, cada módulo reacciona a eventos.

**Decisión.** Cada módulo publica y consume eventos según esta tabla:

| Evento | Publica | Consume |
|---|---|---|
| `ReservaCreada` | Inventario | Informativo |
| `OrdenCreada` | Órdenes | Pagos |
| `PagoAprobado` | Pagos | Inventario, Órdenes, Notificaciones |
| `PagoRechazado` | Pagos | Inventario, Órdenes |
| `BoletoEmitido` | Notificaciones | Órdenes |
| `ReservaExpirada` | Inventario | Órdenes, Pagos |

**Compensación:** `PagoRechazado` hace que Inventario libere la reserva (`LIBERADA`, `reservados--`) y Órdenes marque la orden `RECHAZADA`. `ReservaExpirada` hace que Órdenes marque la orden `CANCELADA`.

El estado de una compra vive en la tabla de órdenes; `ConsultarOrden` es la vista de la Saga. No se crea ningún componente central que dirija el flujo.

**Alternativas consideradas.**
- *Saga orquestada:* más fácil de seguir, pero no es la técnica asignada.

**Consecuencias.**
- Bajo acoplamiento entre módulos.
- El flujo completo no está en un solo lugar; se compensa con `correlation_id` (ADR-0015) y con un diagrama mantenido en `docs/diagramas/`.
- Hay consistencia eventual: tras reservar, la orden y el pago "aparecen un instante después".

**Cómo verificarlo.** Prueba e2e del flujo feliz y de la compensación; el aforo vuelve al valor inicial tras un `PagoRechazado`.

---

## ADR-0006: Anti-sobreventa con UPDATE atómico condicional

- **Estado:** Aceptado

**Contexto.** Es festival por zonas con aforo: no hay asientos individuales, sino cupos. Lo que no puede pasar es que `reservados + vendidos` supere `capacidad` cuando miles de compradores piden a la vez. El enunciado exige una prueba con 200 solicitudes simultáneas.

**Decisión.** Un único `UPDATE` condicional dentro de la transacción de reserva:

```sql
UPDATE zona_aforo
SET reservados = reservados + :cantidad, version = version + 1
WHERE zona_id = :zona
  AND (reservados + vendidos + :cantidad) <= capacidad;
```

- 1 fila afectada: éxito. 0 filas: aforo agotado (`RESOURCE_EXHAUSTED`).
- Red de seguridad adicional: `CHECK (reservados + vendidos <= capacidad)` en la tabla.
- Nunca se lee el contador para decidir en memoria.

**Alternativas consideradas.**
- *`SELECT ... FOR UPDATE`:* correcto, pero más pasos para una lógica que cabe en un solo `UPDATE`.
- *Bloqueo optimista con `version`:* exige reintentos y degrada bajo alta contención.
- *Lock distribuido en Redis:* más piezas que pueden fallar; no es necesario con una sola base de datos.

**Consecuencias.**
- Correcto bajo concurrencia sin lógica adicional y fácil de explicar.
- La fila de la zona es un punto de serialización (contención). Para un festival esto es aceptable en esta fase.
- La prueba no es "un asiento, un ganador": se verifica capacidad 1 (1 éxito) y capacidad N (exactamente N éxitos).

**Cómo verificarlo.** `make test-carga` con 200 goroutines, ejecutado 20 veces seguidas: siempre exactamente N éxitos y `reservados = N`; los perdedores reciben `RESOURCE_EXHAUSTED`, nunca un 500.

---

## ADR-0007: Reservas temporales y job de expiración

- **Estado:** Aceptado

**Contexto.** Una reserva debe expirar a los 10 minutos si no se paga, devolviendo el cupo.

**Decisión.**
- Cada reserva guarda `expira_en`. El TTL es configurable por variable de entorno (10 min por defecto; 20 s en pruebas).
- Un job periódico (cada 30 a 60 s) en **una sola transacción**: selecciona reservas `ACTIVA` vencidas con `FOR UPDATE SKIP LOCKED`, las marca `EXPIRADA`, decrementa `reservados` y escribe `ReservaExpirada` en el outbox.
- El job de expiración es el **único** que libera por tiempo.
- Índice parcial sobre `expira_en` donde `estado = 'ACTIVA'`.

**Alternativas consideradas.**
- *Expirar al consultar (lazy):* el aforo quedaría bloqueado mientras nadie consulte.
- *TTL en Redis con notificación de expiración:* las notificaciones de Redis no son confiables y se pierden si se vacía.

**Consecuencias.**
- La liberación puede retrasarse hasta un intervalo del job (30 a 60 s) respecto a `expira_en`. Se acepta y se documenta.
- `SKIP LOCKED` permite correr varias instancias sin procesar lo mismo dos veces.

**Cómo verificarlo.** Con TTL de 20 s: reservar, esperar, comprobar aforo liberado, reserva `EXPIRADA`, orden `CANCELADA` y evento `ReservaExpirada` publicado una sola vez.

---

## ADR-0008: Máquinas de estado de Reserva y Orden

- **Estado:** Aceptado

**Contexto.** Kafka entrega al menos una vez y puede reordenar entre particiones. Los consumidores reciben eventos repetidos o tardíos.

**Decisión.** El dominio define transiciones válidas y rechaza las demás:

- **Reserva:** `ACTIVA → CONFIRMADA | LIBERADA | EXPIRADA`. Los tres estados finales no cambian.
- **Orden:** `PENDIENTE → PAGADA → COMPLETADA`, o `PENDIENTE → RECHAZADA`, o `PENDIENTE → CANCELADA`.

Los efectos son condicionales: "liberar solo si está `ACTIVA`", "confirmar solo si está `ACTIVA`". Una transición inválida causada por un evento repetido o tardío se registra y se descarta sin error; no se reintenta.

**Alternativas consideradas.**
- *Estados como texto libre sin validación:* un evento fuera de orden podría pasar una reserva `LIBERADA` a `CONFIRMADA`.

**Consecuencias.**
- Protege contra duplicados y desorden aunque falle la capa de idempotencia.
- Hay que decidir qué hacer con transiciones inválidas relevantes (ver ADR-0016).

**Cómo verificarlo.** Pruebas unitarias del dominio que intentan cada transición inválida.

---

## ADR-0009: Patrón Outbox para publicar eventos

- **Estado:** Aceptado

**Contexto.** Guardar en PostgreSQL y publicar en Kafka son dos operaciones separadas; si falla una después de la otra hay estado sin evento o evento sin estado. El auxiliar detendrá Kafka con órdenes en curso.

**Decisión.**
- Los casos de uso llaman a un puerto `PublicadorEventos` cuya implementación **solo inserta una fila en `outbox` dentro de la transacción en curso**. Ningún caso de uso publica a Kafka directamente.
- Un publicador en segundo plano lee filas con `publicado_en IS NULL` en orden, con `FOR UPDATE SKIP LOCKED`, serializa con Avro, publica con key y headers (`correlation_id`, `evento_id`) y marca `publicado_en` **después** del ack de Kafka.
- Si Kafka falla, reintenta con backoff exponencial; las filas se acumulan sin perderse.
- La tabla outbox vive en cada esquema; la lógica del publicador es genérica en `compartido/outbox`.

**Alternativas consideradas.**
- *Publicar a Kafka dentro del caso de uso:* puede perder o inventar eventos.
- *Change Data Capture (Debezium):* más infraestructura de la que pide el enunciado.

**Consecuencias.**
- Entrega al menos una vez: puede haber duplicados si el publicador cae entre el ack y la marca. Por eso existe ADR-0010.
- Latencia extra de hasta el intervalo de sondeo del publicador. Se configura (por ejemplo 200 a 500 ms).
- Hay que limpiar filas publicadas antiguas (tarea de mantenimiento, prioridad baja).

**Cómo verificarlo.** Detener Kafka, crear órdenes, reiniciar Kafka: todos los eventos aparecen, sin pérdida ni duplicados en el efecto final.

---

## ADR-0010: Idempotencia en dos capas (Redis + PostgreSQL)

- **Estado:** Aceptado

**Contexto.** Los consumidores reciben mensajes duplicados. El auxiliar vaciará Redis en vivo, así que Redis no puede ser la única defensa.

**Decisión.**
1. **Capa rápida, Redis:** `SET evento:{consumidor}:{evento_id} NX EX 86400`; si ya existe, se descarta.
2. **Capa de garantía, PostgreSQL:** tabla `eventos_procesados(consumidor, evento_id)` con clave primaria compuesta, insertada **en la misma transacción** que el cambio de estado. Un conflicto significa duplicado: se hace rollback y se confirma el offset.
3. Si Redis no responde o está vacío, el consumidor sigue usando solo PostgreSQL, sin errores.
4. En gRPC, `ReservarAsiento` usa `idempotency_key` único para que un reintento del cliente devuelva la reserva original.

La marca en Redis se escribe **después** de confirmar la transacción, para no marcar como procesado algo que falló.

**Alternativas consideradas.**
- *Solo Redis:* se rompe al vaciarlo.
- *Solo PostgreSQL:* correcto pero más carga en la base; Redis la descarga.

**Consecuencias.**
- Corrección garantizada por la base de datos; Redis es una optimización.
- Cada módulo consumidor necesita su tabla `eventos_procesados`.

**Cómo verificarlo.** Reenviar 10 veces el mismo evento con Redis vaciado: un solo efecto.

---

## ADR-0011: Kafka: tópicos, claves de partición y consumo

- **Estado:** Aceptado

**Contexto.** Kafka solo garantiza orden dentro de una partición. Los eventos de una misma compra deben procesarse en orden.

**Decisión.**
- **Un tópico por evento** (6), con nombre `<modulo>.<evento-en-kebab>` (por ejemplo `inventario.reserva-creada`, `pagos.pago-aprobado`), creados por el contenedor de inicialización.
- **Clave de partición:** `reserva_id` en eventos de reserva y `orden_id` en eventos de orden y pago, de modo que cada flujo de compra quede en una sola partición.
- **Un consumer group por módulo** (`inventario`, `ordenes`, `pagos`, `notificaciones`).
- **Offset confirmado después de procesar**, nunca antes.
- **Mensajes venenosos:** reintentos limitados y luego un tópico de errores (DLQ simple) con el mensaje y el motivo. Nunca se bloquea la partición indefinidamente.
- Número de particiones y réplicas definidos por variables en Compose (una réplica en desarrollo).

**Alternativas consideradas.**
- *Un solo tópico para todos los eventos:* mezcla esquemas y complica los consumidores y el registro de esquemas.
- *Auto-commit de offsets:* puede perder mensajes si el proceso cae a medio procesar.

**Consecuencias.**
- Orden garantizado por compra, no global.
- Como `reserva_id` y `orden_id` son claves distintas, **no hay orden garantizado entre eventos de reserva y de orden**; por eso las máquinas de estado (ADR-0008) son obligatorias.

**Cómo verificarlo.** Revisar con las herramientas de Kafka que los eventos de una misma compra caen en la misma partición.

---

## ADR-0012: Avro y Schema Registry: contrato y compatibilidad

- **Estado:** Aceptado

**Contexto.** El enunciado exige eventos en Avro registrados en Schema Registry. Cambiar un evento afecta a todos sus consumidores.

**Decisión.**
- Seis esquemas `.avsc` en `schemas/avro/`, registrados automáticamente al iniciar (contenedor de inicialización).
- Todos los eventos incluyen: `evento_id` (UUID), `correlation_id`, `ocurrido_en` (timestamp) y el identificador del agregado.
- Subject por tópico con la estrategia `TopicNameStrategy` (`<topico>-value`).
- Compatibilidad **BACKWARD** (los consumidores nuevos leen datos viejos): campos nuevos deben tener valor por defecto.
- `OrdenCreada` incluye `reserva_id` y `expira_en` (ver ADR-0017).

**Alternativas consideradas.**
- *JSON sin esquema:* no cumple el enunciado y no protege contra cambios incompatibles.
- *Compatibilidad FULL:* más restrictiva de lo necesario aquí.

**Consecuencias.**
- Cambiar un evento de forma incompatible es rechazado por el registro; hay que pasar por un ADR.
- El `evento_id` es la base de la idempotencia (ADR-0010).

**Cómo verificarlo.** Intentar registrar una versión incompatible: el Schema Registry la rechaza.

---

## ADR-0013: Contratos gRPC y mapeo de errores

- **Estado:** Aceptado

**Contexto.** La API pública son 5 RPC. Un error genérico (500) no sirve ni al cliente ni al diagnóstico en vivo.

**Decisión.**
- RPC: `ListarEventos`, `ObtenerDisponibilidad`, `ReservarAsiento`, `CrearOrden`, `ConsultarOrden`, definidos en `proto/ticketera/v1/ticketera.proto` y generados con `buf`.
- Los adaptadores gRPC solo traducen entre Protobuf y casos de uso; **sin lógica de negocio**.
- Mapeo de errores de dominio a códigos gRPC:

| Situación | Código |
|---|---|
| Aforo agotado | `RESOURCE_EXHAUSTED` |
| Reserva expirada o estado inválido | `FAILED_PRECONDITION` |
| Recurso inexistente | `NOT_FOUND` |
| Datos inválidos | `INVALID_ARGUMENT` |
| Reintento con la misma idempotency key | Se devuelve el resultado original |
| Sin token o token inválido | `UNAUTHENTICATED` |
| Rol insuficiente o recurso ajeno | `PERMISSION_DENIED` |
| Error no previsto | `INTERNAL` (con detalle solo en logs) |

- Orden de interceptores: correlación → logging → autenticación → autorización.
- Servicio estándar `grpc.health.v1` para el health check.

**Alternativas consideradas.**
- *API REST:* el enunciado pide gRPC.

**Consecuencias.**
- La conversión de errores se concentra en `compartido/errores`.
- Los contratos son la fuente de verdad: se cambian primero y luego el código.

**Cómo verificarlo.** Pruebas del mapeo y una ráfaga de 200 solicitudes donde ninguna respuesta sea `INTERNAL`.

---

## ADR-0014: Autenticación y autorización con Keycloak

- **Estado:** Aceptado

**Contexto.** El enunciado pide Keycloak con OpenID Connect y autorización por rol (`comprador`, `organizador-staff`, `administrador`). El auxiliar puede cambiar la configuración de Keycloak en vivo.

**Decisión.**
- El realm se importa automáticamente al arrancar (`deploy/keycloak/realm.json`) con usuarios de prueba para cada rol.
- Un interceptor gRPC valida el JWT (firma con JWKS en caché, `iss`, `aud`, `exp`) y extrae el rol y el `sub`.
- Matriz de permisos:
  - `comprador`: listar eventos, ver disponibilidad, reservar, crear y consultar **sus** órdenes.
  - `organizador-staff`: consultar órdenes de sus eventos.
  - `administrador`: todo.
- `comprador_id` es el `sub` del token; un comprador nunca puede consultar órdenes de otro.
- Los errores se distinguen: `UNAUTHENTICATED` (token ausente, inválido o expirado) y `PERMISSION_DENIED` (rol insuficiente o recurso ajeno).
- Nunca se registran tokens en los logs.

**Alternativas consideradas.**
- *Validar con introspección en cada llamada:* más lento y deja el servicio dependiente de Keycloak en cada petición.

**Consecuencias.**
- El caché de JWKS debe refrescarse si cambia la clave de firma; si Keycloak se reconfigura, los logs deben decir con claridad qué falló (emisor, audiencia, firma o expiración).

**Cómo verificarlo.** Llamadas con cada rol, con token expirado y sin token, comprobando el código esperado.

---

## ADR-0015: Correlación y logs estructurados

- **Estado:** Aceptado

**Contexto.** Sin orquestador, reconstruir una compra exige poder seguirla entre módulos, gRPC y Kafka.

**Decisión.**
- Logs JSON con `slog` y campos fijos: `ts`, `nivel`, `modulo`, `correlation_id`, `orden_id` / `reserva_id`, `evento`.
- El `correlation_id` se acepta de la metadata gRPC o se genera si falta, se guarda en la fila de outbox, viaja como header de Kafka y el consumidor lo restaura en el contexto antes de procesar.
- Buscando un solo `correlation_id` en los logs debe verse la compra completa, desde la llamada gRPC hasta `BoletoEmitido`.
- Nunca se registran tokens, secretos ni datos de tarjeta.

**Alternativas consideradas.**
- *Trazado distribuido completo (OpenTelemetry):* mejor, pero fuera del alcance de esta fase.

**Consecuencias.**
- Todo código que loguee dentro de un flujo debe usar el contexto con el `correlation_id`; un log sin id rompe la trazabilidad.

**Cómo verificarlo.** Ejecutar una compra completa y filtrar los logs por su `correlation_id`.

---

## ADR-0016: Pago tardío tras expiración de la reserva

- **Estado:** **Propuesto** (confirmar con el equipo y, si es posible, con el auxiliar)

**Contexto.** Puede llegar un `PagoAprobado` cuando la reserva ya fue expirada por el job (o está a punto de expirar). El cupo pudo haberse entregado a otro comprador, así que ya no se puede confirmar sin riesgo de sobreventa.

**Decisión propuesta.** Defensa en dos niveles:
1. **Prevención:** Pagos no cobra si faltan menos de un margen de seguridad (por ejemplo 30 s) para `expira_en`; en ese caso publica `PagoRechazado` con motivo `RESERVA_EXPIRADA`.
2. **Caso residual:** si Inventario recibe `PagoAprobado` y la reserva ya no está `ACTIVA`, **no confirma**. Intenta una re-reserva atómica con el UPDATE del ADR-0006; si hay cupo, confirma; si no, registra el incidente con nivel `ERROR` y `correlation_id` para reembolso manual.

El job de expiración sigue siendo el único que libera por tiempo.

**Alternativas consideradas.**
- *Evento nuevo `PagoRevertido` / `ReembolsoSolicitado`:* es la solución completa de una Saga real (compensar el pago), pero añade un séptimo evento al contrato del enunciado. Se puede adoptar si el auxiliar lo aprueba.
- *Extender la reserva al iniciar el pago:* reduce la ventana, pero cambia la regla de los 10 minutos.

**Consecuencias.**
- La prevención reduce mucho la ventana de carrera, pero no la elimina; el caso residual queda documentado y es explicable en la calificación.
- Se renuncia (por ahora) a un reembolso automático.

**Cómo verificarlo.** Prueba e2e con TTL corto: pago iniciado cerca del vencimiento no sobrevende ni deja el aforo inconsistente.

---

## ADR-0017: Datos que cruzan módulos: cómo valida Órdenes y Pagos la reserva

- **Estado:** **Propuesto**

**Contexto.** `CrearOrden` debe comprobar que la reserva existe, es del comprador y está vigente (ADR-0004), y Pagos debe conocer la vigencia (ADR-0016). Pero los módulos no pueden leer tablas ajenos ni importarse entre sí (ADR-0002 y ADR-0003).

**Decisión propuesta.**
- **Órdenes → Inventario (síncrono, al crear la orden):** Órdenes define un puerto `ConsultaReservas` en su capa de aplicación. Un adaptador lo implementa llamando al contrato gRPC de Inventario (también dentro del monolito), sin importar su código. Se cablea en `cmd/monolito`.
- **Pagos (asíncrono):** `OrdenCreada` incluye `reserva_id`, `expira_en`, monto y comprador, de modo que Pagos decide con los datos del evento, sin consultar a nadie.

**Alternativas consideradas.**
- *Órdenes guarda una copia local de reservas alimentada por `ReservaCreada`:* desacopla del todo, pero introduce una ventana donde la copia aún no llegó y `CrearOrden` fallaría legítimamente.
- *Consulta directa a la tabla de Inventario:* prohibido.

**Consecuencias.**
- Hay un acoplamiento síncrono Órdenes → Inventario en `CrearOrden`; se acepta porque ocurre en el camino del comprador, no dentro de la Saga.
- El monto debe venir de Catálogo (precio por zona): decidir si lo resuelve Órdenes consultando Catálogo por puerto o si viaja desde la reserva.

**Cómo verificarlo.** `make lint` no reporta imports cruzados y `CrearOrden` rechaza reservas ajenas, inexistentes o expiradas.

---

## ADR-0018: Simulación de fallas en Pagos

- **Estado:** Aceptado

**Contexto.** El módulo de Pagos es un cobro simulado con fallas configurables (tarjeta rebotada, fondos insuficientes) y debe poder demostrarse en vivo.

**Decisión.**
- Una pasarela simulada, implementada como adaptador (`pagos/adaptadores/simulador`) detrás de un puerto `PasarelaPago`.
- Reglas **deterministas** por defecto, basadas en el número de tarjeta de prueba (por ejemplo terminada en `0000` → `TARJETA_REBOTADA`, terminada en `1111` → `FONDOS_INSUFICIENTES`, cualquier otra → aprobada).
- Variables de entorno opcionales para forzar un modo (aprobar siempre, rechazar siempre, tasa aleatoria) y para agregar latencia simulada.
- Motivos de rechazo presentes en `PagoRechazado`: `TARJETA_REBOTADA`, `FONDOS_INSUFICIENTES` (más `RESERVA_EXPIRADA` si se adopta ADR-0016).
- Nunca se almacena ni se registra un número de tarjeta completo.

**Alternativas consideradas.**
- *Solo aleatoriedad:* no permite demostrar un caso concreto bajo demanda.

**Consecuencias.**
- Fácil de probar y de demostrar la compensación; en una fase posterior se puede reemplazar el adaptador sin tocar el dominio.

**Cómo verificarlo.** Con tarjeta `...0000` la orden termina `RECHAZADA` y el aforo vuelve al valor anterior.

---

## ADR-0019: Estrategia de pruebas y ensayo de caos

- **Estado:** Aceptado

**Contexto.** La calificación incluye troubleshooting en vivo: el auxiliar detendrá Kafka con órdenes en curso, vaciará Redis, cambiará la configuración de Keycloak o lanzará una ráfaga sobre la misma zona.

**Decisión.** Cuatro niveles de prueba:
1. **Unitarias de dominio:** transiciones de estado y reglas de aforo, sin infraestructura.
2. **Integración con `testcontainers`:** repositorios, outbox y consumidor idempotente contra Postgres, Kafka y Redis reales.
3. **Carga concurrente:** 200 solicitudes (capacidad 1 y capacidad N), repetida 20 veces.
4. **Extremo a extremo y caos:** flujo feliz, rechazo con compensación, expiración y los cuatro escenarios del auxiliar. Cada escenario tiene una entrada en `docs/troubleshooting.md` con síntoma, dónde mirar en los logs y cómo corregir.

Se realizan al menos dos simulacros completos en una máquina limpia (`docker compose down -v && docker compose up`), donde cada integrante explica una capa que no construyó.

**Alternativas consideradas.**
- *Solo pruebas manuales:* no son repetibles ni detectan regresiones.

**Consecuencias.**
- Más tiempo invertido en pruebas, compensado por menos sorpresas en la calificación.

**Cómo verificarlo.** Checklist de "listo para calificar" del plan, completo.

---

## Decisiones abiertas para cerrar pronto

| Tema | Pregunta | Quién decide |
|---|---|---|
| ADR-0004 | ¿El auxiliar espera que la Saga arranque con `ReservaCreada` en lugar de `CrearOrden`? | Equipo + auxiliar |
| ADR-0016 | ¿Se permite un evento extra de reembolso o se queda la solución con margen más registro del incidente? | Equipo + auxiliar |
| ADR-0017 | ¿De dónde sale el monto de la orden (Catálogo por puerto o dato de la reserva)? | Equipo |
| ADR-0012 | ¿Compatibilidad BACKWARD es suficiente o el auxiliar espera otra? | Equipo |
| ADR-0007 | ¿Intervalo del job de expiración (30 s o 60 s) y TTL de pruebas? | Equipo |
