# Contratos: eventos, tópicos y API gRPC

Fuente de verdad de lo que el Bloque 0 deja cerrado. Si algo aquí cambia, se cambia **primero** el contrato (`.proto` o `.avsc`), luego este documento y luego el código.

## 1. Convenciones

| Tema | Convención |
|---|---|
| Identificadores | UUID v4 en texto, salvo `comprador_id` (el `sub` del token de Keycloak, texto) |
| Fechas | UTC. En Avro `timestamp-millis`; en Protobuf `google.protobuf.Timestamp` |
| Dinero | Siempre en centavos (`int64` / `long`) más `moneda` ISO 4217. Nunca decimales |
| Nombres | Español, `snake_case` en campos, `PascalCase` en mensajes y eventos |
| Comprador | Sale del token, **nunca** del cuerpo de la solicitud |
| Datos de pago | Solo `tarjeta_ultimos4` (datos de prueba). Nunca un número completo, ni en BD ni en logs |

**Glosario para evitar confusiones:** `evento_id` en un mensaje Avro es el id **del mensaje** (sirve para idempotencia). El evento del festival se llama `catalogo_evento_id` en Avro y `evento_id` en los mensajes gRPC de Catálogo, Inventario y Órdenes.

## 2. Eventos de dominio (Avro)

Archivos en `schemas/avro/`. Todos comparten el **sobre** (tres primeros campos):

| Campo | Tipo | Uso |
|---|---|---|
| `evento_id` | uuid | Id único del mensaje; clave de idempotencia |
| `correlation_id` | string | Id de correlación de la compra |
| `ocurrido_en` | timestamp-millis | Cuándo ocurrió el hecho |

| Evento | Publica | Consume | Tópico | Clave de partición | Campos propios |
|---|---|---|---|---|---|
| `ReservaCreada` | Inventario | Informativo | `inventario.reserva-creada` | `reserva_id` | `reserva_id`, `zona_id`, `catalogo_evento_id`, `comprador_id`, `cantidad`, `expira_en` |
| `OrdenCreada` | Órdenes | Pagos | `ordenes.orden-creada` | `orden_id` | `orden_id`, `reserva_id`, `zona_id`, `catalogo_evento_id`, `comprador_id`, `cantidad`, `monto_centavos`, `moneda`, `tarjeta_ultimos4`, `reserva_expira_en` |
| `PagoAprobado` | Pagos | Inventario, Órdenes, Notificaciones | `pagos.pago-aprobado` | `orden_id` | `pago_id`, `orden_id`, `reserva_id`, `zona_id`, `catalogo_evento_id`, `comprador_id`, `cantidad`, `monto_centavos`, `moneda` |
| `PagoRechazado` | Pagos | Inventario, Órdenes | `pagos.pago-rechazado` | `orden_id` | `pago_id`, `orden_id`, `reserva_id`, `comprador_id`, `motivo`, `detalle?` |
| `BoletoEmitido` | Notificaciones | Órdenes | `notificaciones.boleto-emitido` | `orden_id` | `boleto_id`, `orden_id`, `comprador_id`, `catalogo_evento_id`, `zona_id`, `cantidad`, `codigo_qr` |
| `ReservaExpirada` | Inventario | Órdenes, Pagos | `inventario.reserva-expirada` | `reserva_id` | `reserva_id`, `zona_id`, `comprador_id`, `cantidad`, `expiro_en` |

**Por qué los eventos llevan datos "copiados"** (`zona_id`, `cantidad`, `catalogo_evento_id`...): cada consumidor debe poder actuar con lo que trae el mensaje, sin leer tablas ni llamar a otros módulos. Es lo que permite extraer servicios en la Fase 2.

**`motivo` de `PagoRechazado`:** `TARJETA_REBOTADA`, `FONDOS_INSUFICIENTES`, `RESERVA_EXPIRADA` (este último depende de ADR-0016) y `DESCONOCIDO` (valor por defecto del enum para que un símbolo nuevo no rompa a consumidores viejos).

### Reglas de evolución (compatibilidad BACKWARD)

- Campo nuevo: debe tener `default`.
- Prohibido: borrar campos sin default, cambiar tipos, renombrar.
- Subject por tópico: `<topico>-value` (`TopicNameStrategy`).
- Cualquier cambio incompatible requiere ADR.

## 3. Tópicos

| Tópico | Particiones (dev) | Réplicas (dev) |
|---|---|---|
| `inventario.reserva-creada` | 3 | 1 |
| `ordenes.orden-creada` | 3 | 1 |
| `pagos.pago-aprobado` | 3 | 1 |
| `pagos.pago-rechazado` | 3 | 1 |
| `notificaciones.boleto-emitido` | 3 | 1 |
| `inventario.reserva-expirada` | 3 | 1 |
| `dlq.inventario` | 1 | 1 |
| `dlq.ordenes` | 1 | 1 |
| `dlq.pagos` | 1 | 1 |
| `dlq.notificaciones` | 1 | 1 |

- **Consumer groups:** uno por módulo (`inventario`, `ordenes`, `pagos`, `notificaciones`).
- **DLQ:** un tópico por módulo consumidor; recibe el mensaje original más los headers `error_motivo` y `error_intentos`.
- **Orden:** garantizado solo dentro de una misma clave. Entre `reserva_id` y `orden_id` **no hay orden**; por eso existen las máquinas de estado y el tratamiento de "evento adelantado" (ver `estados-y-saga.md`).
- **Consumidores de más de un tópico:** Inventario (`pagos.pago-aprobado`, `pagos.pago-rechazado`), Órdenes (`pagos.pago-aprobado`, `pagos.pago-rechazado`, `notificaciones.boleto-emitido`, `inventario.reserva-expirada`), Pagos (`ordenes.orden-creada`, `inventario.reserva-expirada`), Notificaciones (`pagos.pago-aprobado`).

### Headers de cada mensaje Kafka

| Header | Valor |
|---|---|
| `correlation_id` | Igual al del cuerpo |
| `evento_id` | Igual al del cuerpo |
| `tipo_evento` | Nombre del evento (`PagoAprobado`, ...) |
| `modulo_origen` | Módulo que publica |

## 4. API gRPC

Archivos en `proto/ticketera/v1/`. Un servicio por módulo, para poder extraerlos en la Fase 2.

### RPC públicos (los 5 del enunciado)

| RPC | Servicio | Roles | Request → Response |
|---|---|---|---|
| `ListarEventos` | `CatalogoService` | comprador, organizador-staff, administrador | paginación → `Evento[]` |
| `ObtenerDisponibilidad` | `InventarioService` | comprador, organizador-staff, administrador | `evento_id` → disponibles por zona |
| `ReservarAsiento` | `InventarioService` | comprador, administrador | `zona_id`, `cantidad`, `idempotency_key` → `Reserva` |
| `CrearOrden` | `OrdenesService` | comprador, administrador | `reserva_id`, `metodo_pago`, `idempotency_key` → `Orden` |
| `ConsultarOrden` | `OrdenesService` | comprador (sus órdenes), organizador-staff (sus eventos), administrador | `orden_id` → `Orden` |

### RPC internos (ADR-0017)

`InventarioInterno.ObtenerReserva` y `CatalogoInterno.ObtenerZona`, para que Órdenes valide la reserva y congele el precio en `CrearOrden`. Se sirven por una conexión en memoria (`bufconn`) dentro del monolito, **sin** registrarse en el listener público.

### Errores por RPC

| RPC | Situación | Código |
|---|---|---|
| Todos | Sin token, token inválido o expirado | `UNAUTHENTICATED` |
| Todos | Rol insuficiente o recurso ajeno | `PERMISSION_DENIED` |
| Todos | Error no previsto (detalle solo en logs) | `INTERNAL` |
| `ListarEventos` | `tamano_pagina` negativo, token de página inválido | `INVALID_ARGUMENT` |
| `ObtenerDisponibilidad` | Evento inexistente | `NOT_FOUND` |
| `ReservarAsiento` | `cantidad` fuera de rango, `idempotency_key` vacía, ids mal formados | `INVALID_ARGUMENT` |
| `ReservarAsiento` | Zona inexistente | `NOT_FOUND` |
| `ReservarAsiento` | Aforo insuficiente | `RESOURCE_EXHAUSTED` |
| `CrearOrden` | `reserva_id` mal formado, `metodo_pago` ausente | `INVALID_ARGUMENT` |
| `CrearOrden` | Reserva inexistente | `NOT_FOUND` |
| `CrearOrden` | Reserva de otro comprador | `PERMISSION_DENIED` |
| `CrearOrden` | Reserva expirada, liberada o confirmada | `FAILED_PRECONDITION` |
| `ConsultarOrden` | Orden inexistente | `NOT_FOUND` |
| `ConsultarOrden` | Orden de otro comprador | `PERMISSION_DENIED` |

### Idempotencia y metadata

- **`ReservarAsiento`:** `idempotency_key` única por comprador. Repetirla devuelve la reserva original con el mismo `reserva_id`, sin tocar el aforo.
- **`CrearOrden`:** una reserva solo puede tener una orden. Repetir la llamada sobre la misma reserva devuelve la orden existente (con `idempotency_key` igual o distinta).
- **Metadata de entrada:** `authorization: Bearer <jwt>` y opcionalmente `x-correlation-id`. Si falta, se genera uno y se devuelve en la metadata de respuesta.

### Validaciones de entrada

| Campo | Regla |
|---|---|
| `cantidad` | Entre 1 y `MAX_CUPOS_POR_RESERVA` (configurable; **propuesta: 6**) |
| `tamano_pagina` | 0 (usa el valor por defecto) a 100 |
| `idempotency_key` | 1 a 128 caracteres |
| `tarjeta_ultimos4` | 4 dígitos |
| IDs | UUID válido |

## 5. Decisiones que este Bloque 0 asume (para confirmar)

| Tema | Asunción | ADR |
|---|---|---|
| Monto de la orden | Órdenes obtiene el precio de la zona desde Catálogo (`CatalogoInterno.ObtenerZona`), lo multiplica por `cantidad` y lo **congela** en la orden. `OrdenCreada` lleva el monto | 0017 (abierto) |
| Eventos con datos copiados | `OrdenCreada` y `PagoAprobado` llevan `zona_id`, `cantidad` y `catalogo_evento_id` para que Pagos, Inventario y Notificaciones no consulten a otros | 0012 |
| Tope de cupos por reserva | 6 por reserva, configurable | nuevo (menor) |
| `RESERVA_EXPIRADA` en `PagoRechazado` | Incluido en el enum; se usa solo si se acepta ADR-0016 | 0016 (abierto) |
| DLQ | Un tópico por módulo consumidor | 0011 |

## 6. Criterio de cierre del Bloque 0

- [ ] Los 5 `.proto` compilan con `buf generate` (o `protoc`) y se revisaron los tres integrantes.
- [ ] Los 6 `.avsc` se registran en Schema Registry y se probó serializar y leer cada uno.
- [ ] Las tablas de este documento coinciden con los archivos de contrato.
- [ ] Las máquinas de estado y los diagramas de la Saga están aprobados (`estados-y-saga.md`).
- [ ] Las decisiones abiertas de ADR-0004, 0012, 0016 y 0017 están cerradas o asumidas por escrito.
- [ ] Cada integrante puede explicar, sin mirar, "qué trae `PagoAprobado` y quién lo consume".
