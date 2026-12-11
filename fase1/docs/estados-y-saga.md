# Máquinas de estado y diagramas de la Saga

Los diagramas usan Mermaid (se ven en GitHub, GitLab y la mayoría de editores de Markdown).

## 1. Máquina de estados de la Reserva (Inventario)

```mermaid
stateDiagram-v2
    [*] --> ACTIVA: ReservarAsiento
    ACTIVA --> CONFIRMADA: PagoAprobado
    ACTIVA --> LIBERADA: PagoRechazado (compensación)
    ACTIVA --> EXPIRADA: job de expiración
    CONFIRMADA --> [*]
    LIBERADA --> [*]
    EXPIRADA --> [*]
```

| Desde | Hacia | Disparador | Efecto sobre el aforo |
|---|---|---|---|
| (nueva) | ACTIVA | `ReservarAsiento` | `reservados += cantidad` |
| ACTIVA | CONFIRMADA | `PagoAprobado` | `reservados -= cantidad`, `vendidos += cantidad` |
| ACTIVA | LIBERADA | `PagoRechazado` | `reservados -= cantidad` |
| ACTIVA | EXPIRADA | job de expiración | `reservados -= cantidad` |

Los tres estados finales **no cambian nunca**.

## 2. Máquina de estados de la Orden (Órdenes)

```mermaid
stateDiagram-v2
    [*] --> PENDIENTE: CrearOrden
    PENDIENTE --> PAGADA: PagoAprobado
    PAGADA --> COMPLETADA: BoletoEmitido
    PENDIENTE --> RECHAZADA: PagoRechazado
    PENDIENTE --> CANCELADA: ReservaExpirada
    COMPLETADA --> [*]
    RECHAZADA --> [*]
    CANCELADA --> [*]
```

| Desde | Hacia | Disparador |
|---|---|---|
| (nueva) | PENDIENTE | `CrearOrden` (publica `OrdenCreada`) |
| PENDIENTE | PAGADA | `PagoAprobado` |
| PAGADA | COMPLETADA | `BoletoEmitido` |
| PENDIENTE | RECHAZADA | `PagoRechazado` (guarda el `motivo`) |
| PENDIENTE | CANCELADA | `ReservaExpirada` |

## 3. Máquina de estados del Pago (Pagos, interna)

```mermaid
stateDiagram-v2
    [*] --> RECIBIDO: OrdenCreada
    RECIBIDO --> APROBADO: pasarela aprueba
    RECIBIDO --> RECHAZADO: pasarela rechaza o reserva por vencer
    RECIBIDO --> DESCARTADO: ReservaExpirada
    APROBADO --> [*]
    RECHAZADO --> [*]
    DESCARTADO --> [*]
```

## 4. Qué hace cada consumidor ante un evento (incluidos los "raros")

El dominio rechaza transiciones inválidas. Cuando un evento no encaja con el estado actual, **no se lanza error ni se reintenta salvo donde se indica**: se registra y se confirma el offset.

| Consumidor | Evento | Estado actual | Resultado |
|---|---|---|---|
| Inventario | `PagoAprobado` | reserva ACTIVA | CONFIRMADA y ajustar aforo |
| Inventario | `PagoAprobado` | reserva CONFIRMADA | Duplicado: no hacer nada |
| Inventario | `PagoAprobado` | reserva EXPIRADA o LIBERADA | **Caso ADR-0016:** intentar re-reserva atómica; si no hay cupo, log `ERROR` con `correlation_id` (reembolso manual) |
| Inventario | `PagoRechazado` | reserva ACTIVA | LIBERADA y `reservados -= cantidad` |
| Inventario | `PagoRechazado` | reserva LIBERADA o EXPIRADA | Duplicado o tardío: no hacer nada |
| Inventario | `PagoRechazado` | reserva CONFIRMADA | Inconsistencia: log `ERROR`, sin cambio |
| Órdenes | `PagoAprobado` | orden PENDIENTE | PAGADA |
| Órdenes | `PagoAprobado` | orden PAGADA o COMPLETADA | Duplicado: no hacer nada |
| Órdenes | `PagoAprobado` | orden CANCELADA | Incidente (pago sobre orden cancelada): log `ERROR`, sin cambio |
| Órdenes | `PagoRechazado` | orden PENDIENTE | RECHAZADA con `motivo` |
| Órdenes | `PagoRechazado` | cualquier otro | No hacer nada (log `WARN`) |
| Órdenes | `BoletoEmitido` | orden PAGADA | COMPLETADA y guardar boleto |
| Órdenes | `BoletoEmitido` | orden PENDIENTE | **Evento adelantado** (viene de otro tópico): reintento con backoff corto, máximo 5 intentos, luego DLQ |
| Órdenes | `BoletoEmitido` | orden COMPLETADA | Duplicado: no hacer nada |
| Órdenes | `ReservaExpirada` | orden PENDIENTE | CANCELADA |
| Órdenes | `ReservaExpirada` | no existe orden para esa `reserva_id` | Normal (el comprador nunca llamó a `CrearOrden`): no hacer nada |
| Órdenes | `ReservaExpirada` | orden PAGADA o COMPLETADA | Incidente: log `ERROR`, sin cambio |
| Pagos | `OrdenCreada` | pago no existe | Crear pago y cobrar (o rechazar por `RESERVA_EXPIRADA` si falta menos del margen) |
| Pagos | `OrdenCreada` | pago ya existe | Duplicado: reemitir el resultado ya guardado solo si el evento original no salió (lo cubre el outbox); si no, nada |
| Pagos | `ReservaExpirada` | pago RECIBIDO | DESCARTADO |
| Pagos | `ReservaExpirada` | pago APROBADO o RECHAZADO | No hacer nada |
| Notificaciones | `PagoAprobado` | boleto no existe | Emitir boleto y `BoletoEmitido` |
| Notificaciones | `PagoAprobado` | boleto ya existe (misma `orden_id`) | Duplicado: no hacer nada (restricción única) |

## 5. Flujo feliz

```mermaid
sequenceDiagram
    autonumber
    actor C as Comprador
    participant INV as Inventario
    participant ORD as Órdenes
    participant PAG as Pagos
    participant NOT as Notificaciones

    C->>INV: gRPC ReservarAsiento
    INV-->>C: Reserva ACTIVA (expira en 10 min)
    INV--)INV: outbox: ReservaCreada
    C->>ORD: gRPC CrearOrden
    ORD->>INV: ObtenerReserva (interno)
    ORD-->>C: Orden PENDIENTE
    ORD--)PAG: OrdenCreada
    PAG--)INV: PagoAprobado
    PAG--)ORD: PagoAprobado
    PAG--)NOT: PagoAprobado
    INV->>INV: reserva CONFIRMADA (reservados--, vendidos++)
    ORD->>ORD: orden PAGADA
    NOT--)ORD: BoletoEmitido
    ORD->>ORD: orden COMPLETADA
    C->>ORD: gRPC ConsultarOrden
    ORD-->>C: COMPLETADA + boleto con QR
```

## 6. Compensación: pago rechazado

```mermaid
sequenceDiagram
    autonumber
    participant ORD as Órdenes
    participant PAG as Pagos
    participant INV as Inventario

    ORD--)PAG: OrdenCreada
    PAG--)INV: PagoRechazado (TARJETA_REBOTADA | FONDOS_INSUFICIENTES)
    PAG--)ORD: PagoRechazado
    INV->>INV: reserva LIBERADA, reservados--
    ORD->>ORD: orden RECHAZADA (guarda motivo)
```

## 7. Expiración antes de pagar

```mermaid
sequenceDiagram
    autonumber
    participant JOB as Job de expiración
    participant INV as Inventario
    participant ORD as Órdenes
    participant PAG as Pagos

    JOB->>INV: reservas ACTIVA vencidas (SKIP LOCKED)
    INV->>INV: EXPIRADA, reservados--, outbox
    INV--)ORD: ReservaExpirada
    INV--)PAG: ReservaExpirada
    ORD->>ORD: orden CANCELADA (si existe y está PENDIENTE)
    PAG->>PAG: pago DESCARTADO (si está RECIBIDO)
```

## 8. Quién escribe qué estado

Regla para que ningún módulo toque datos ajenos:

| Estado | Lo escribe únicamente |
|---|---|
| `Reserva.estado`, `zona_aforo` | Inventario |
| `Orden.estado` | Órdenes |
| `Pago.estado` | Pagos |
| `Boleto` | Notificaciones |

## 9. Cómo explicar la Saga en la calificación (guion corto)

1. "No hay orquestador: cada módulo reacciona a eventos y publica los suyos."
2. "El estado de una compra vive en la tabla de órdenes; `ConsultarOrden` es la vista de la Saga."
3. "Si el pago falla, `PagoRechazado` hace que Inventario libere el cupo: esa es la compensación."
4. "Todo evento sale por Outbox y todo consumidor es idempotente, así que duplicados y reinicios de Kafka no cambian el resultado."
5. "Con el `correlation_id` se reconstruye cualquier compra en los logs."
