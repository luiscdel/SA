# Carril B: núcleo transaccional

## Propósito

Este documento describe el alcance, el funcionamiento y las instrucciones de uso de las implementaciones del Carril B: **Catálogo, Inventario y Órdenes**.

Estado actual: los contratos, el dominio y los adaptadores en memoria están implementados. Falta completar persistencia Postgres, consumidores, expiración y integración real con los otros carriles.

## 1. Alcance implementado

| Área | Estado | Ubicación |
|---|---|---|
| Contratos de casos de uso | Completo para G0 | `internal/{catalogo,inventario,ordenes}/aplicacion/` |
| Migraciones | Escritas, sin ejecutar ni validar en Postgres | `migrations/{catalogo,inventario,ordenes}/` |
| Dominio de Inventario | Completo con pruebas | `internal/inventario/dominio/` |
| Reservar cupo en memoria | Completo con pruebas concurrentes | `internal/inventario/aplicacion/` |
| Adaptador de Inventario en memoria | Completo | `internal/inventario/adaptadores/memoria/` |
| Datos semilla de Catálogo | Completo | `internal/catalogo/adaptadores/memoria/` |
| Dominio de Órdenes | Completo con pruebas | `internal/ordenes/dominio/` |
| Script de carga | Completo contra adaptador en memoria | `scripts/carga_concurrente/` |
| Objetivo repetible de carga | Completo | `Makefile:test-carga` |

## 2. Arquitectura del Carril B

```text
cmd/monolito
├── catálogo: repositorio -> casos de uso -> contratos gRPC
├── inventario: repositorio -> reservar cupo -> reserva/outbox lógica
└── órdenes: dominio -> casos de uso -> puertos hacia C y eventos
```

Cada módulo sigue arquitectura hexagonal:

- `dominio/`: reglas de negocio sin infraestructura.
- `aplicacion/`: casos de uso e interfaces que definen las dependencias.
- `adaptadores/memoria/`: implementación temporal para probar sin Postgres.
- `migrations/`: estructura y semilla propietarias de cada módulo.

Los módulos no importan directamente a otros módulos. Catálogo e Inventario exponen sus datos mediante casos de uso o puertos definidos por Órdenes.

## 3. Implementaciones disponibles

### 3.1 Catálogo

Catálogo proporciona:

- Dos eventos de ejemplo.
- Tres zonas por evento.
- Paginación estable.
- Consulta de precio por zona.

La semilla usa los mismos UUID en memoria y SQL. Los consumidores de Órdenes utilizan esta información para congelar el precio de una reserva.

Caso de uso principal:

- `ListarEventos`
- `ObtenerZona`

### 3.2 Inventario

El agregado `ZonaAforo` controla:

- `capacidad`
- `reservados`
- `vendidos`

La operación `ReservarCupo`:

1. Valida comprador, zona, clave de idempotencia y cantidad.
2. Busca una reserva creada con la misma clave del comprador.
3. Ejecuta todo dentro de una transacción conceptual.
4. Solicita el incremento atómico de aforo al repositorio.
5. Crea la reserva activa con TTL.
6. Inserta `ReservaCreada` en la outbox lógica.

La clave de idempotencia es única por comprador, según `docs/contratos.md`.

### 3.3 Máquinas de estado

Reserva:

```text
ACTIVA -> CONFIRMADA
ACTIVA -> LIBERADA
ACTIVA -> EXPIRADA
```

Orden:

```text
PENDIENTE -> PAGADA -> COMPLETADA
PENDIENTE -> RECHAZADA
PENDIENTE -> CANCELADA
```

Las transiciones están validadas en dominio. Eventos repetidos o adelantados producen `ErrTransicionInvalida` y el estado no cambia.

### 3.4 Órdenes

El dominio contiene la entidad `Orden`, sus estados, rechazos y boletos. También define los puertos:

- `ConsultaReservas`
- `ConsultaZonas`

Los contratos permiten que el Carril C programe adaptadores gRPC mientras las implementaciones reales del caso de uso continúan evolucionando.

## 4. Contratos utilizados por Carril C

| RPC público | Caso de uso | Implementación disponible |
|---|---|---|
| `ListarEventos` | `catalogo.ListarEventos` | Memoria |
| `ObtenerDisponibilidad` | `inventario.ObtenerDisponibilidad` | Memoria |
| `ReservarAsiento` | `inventario.ReservarCupo` | Memoria |
| `CrearOrden` | `ordenes.CrearOrden` | Pendiente implementación real |
| `ConsultarOrden` | `ordenes.ConsultarOrden` | Pendiente implementación real |

Los puertos internos de Órdenes son:

- `InventarioInterno.ObtenerReserva`
- `CatalogoInterno.ObtenerZona`

## 5. Cómo utilizar el código actual

Desde `fase1/`:

```bash
cd fase1
go test ./...
go vet ./...
```

Ejecutar una carga para capacidad 1:

```bash
make load CAPACIDAD=1
```

Ejecutar una carga para capacidad 50:

```bash
make load CAPACIDAD=50
```

Ejecutar la carga 20 veces para capacidad 1 y 20 veces para capacidad 50:

```bash
make test-carga
```

Ejecutar pruebas específicas de concurrencia e idempotencia:

```bash
go test -race -count=20 -run 'Rafaga|IdempotencyKey' ./internal/inventario/aplicacion/
```

## 6. Qué demuestra el script actual

Para 200 solicitudes concurrentes:

- Capacidad 1: exactamente 1 éxito y 199 respuestas agotadas.
- Capacidad N: exactamente N éxitos y el resto agotado.
- Cantidad mayor a 1: la suma reservada nunca supera la capacidad.
- Reintentos secuenciales: devuelven la misma reserva.
- Reintentos concurrentes: producen una sola reserva.
- Cada reserva exitosa produce un único evento en la outbox lógica.
- No se producen errores inesperados.

El script utiliza el adaptador en memoria y un mutex. Por ello demuestra la lógica del caso de uso, pero **no** reemplaza la prueba real contra PostgreSQL.

## 7. Tareas completas

- Contratos de casos de uso.
- Dominio de Reserva, ZonaAforo y Orden.
- Reglas de transición.
- Caso de uso `ReservarCupo` con idempotencia.
- Adaptador en memoria de Inventario y Catálogo.
- Migraciones SQL iniciales y semilla.
- Prueba de concurrencia en memoria.
- Script de carga y objetivo `make test-carga`.

## 8. Tareas pendientes de Carril B

| Prioridad | Tarea | Prerequisito |
|---|---|---|
| Crítica | Repositorio PostgreSQL de Catálogo e Inventario | Driver Postgres / esquema levantado |
| Crítica | `UPDATE` condicional real con `WHERE` y resultado de filas | PostgreSQL |
| Crítica | Transacción real dentro de `ReservarCupo` | Puerto real del Carril A |
| Crítica | Implementación real de `CrearOrden` y `ConsultarOrden` | ADR-0017 y puertos internos |
| Crítica | Job de expiración con `FOR UPDATE SKIP LOCKED` | Outbox real del Carril A |
| Alta | Consumidores de Inventario y Órdenes | Kafka e idempotencia de A |
| Alta | Script de carga contra gRPC/PostgreSQL | Servidor gRPC de C |
| Alta | Pruebas de integración con Testcontainers | PostgreSQL, Kafka y Redis |

## 9. Dependencias entre carriles

### Carril A

B necesita que A entregue:

- Implementación real de `Tx`.
- Implementación real de `PublicadorEventos`.
- Publicador Outbox.
- Consumidor con idempotencia y commit posterior.
- Propagación de `correlation_id`.

B debe integrar esas interfaces en el repositorio y la reserva real.

### Carril C

C necesita que B entregue:

- Casos de uso reales de Catálogo e Inventario.
- `ObtenerReserva` real.
- `CrearOrden` y `ConsultarOrden` reales.

C debe implementar los adaptadores gRPC y externos; B no debe contener lógica de transporte.

## 10. Decisiones pendientes

- ADR-0016: comportamiento de pagos tardíos.
- ADR-0017: precio y validación de la reserva al crear la orden.
- Alcance exacto de `organizador-staff` al consultar órdenes.
- Linter y cobertura reales.
- Validación de migraciones con Postgres desde cero.

## 11. Plan de desarrollo futuro del documento

Este archivo debe mantenerse como una guía de estado, no como una duplicación completa de los planes técnicos.

### Contenido que debe agregar cada PR

1. Nueva implementación: ruta exacta y responsabilidad.
2. Estado: completado, parcial, bloqueado o pendiente.
3. Dependencias: Carril A, C o ninguna.
4. Comandos verificables.
5. Prueba que demuestra el cierre.
6. Limitaciones conocidas.

### Convención de actualización

- Actualizar una tarea solo después de ejecutar sus pruebas.
- Marcar como completo únicamente con código persistente y comando verificable.
- No afirmar que PostgreSQL o Kafka están completos si solo existen pruebas en memoria.
- Mantener separados los contratos congelados de las implementaciones futuras.
- Agregar ADR para cambios incompatibles o decisiones abiertas.
- Revisar las secciones de estado y pendientes al superar un gate G0-G4.

### Secuencia recomendada de contenido

1. Alcance implementado.
2. Funcionamiento de Catálogo, Inventario y Órdenes.
3. Contratos para Carril C.
4. Uso y comandos.
5. Pruebas completadas.
6. Pendientes y dependencias.
7. Plan siguiente o gate objetivo.

## 12. Criterios de cierre del trabajo documentado

- Los estados coinciden con el repositorio.
- Los comandos indican el directorio donde deben ejecutarse.
- Se distingue claramente memoria, PostgreSQL y gRPC.
- Las responsabilidades de cada carril quedan visibles.
- Cada tarea pendiente identifica su dependencia.
- Ninguna decisión cerrada se presenta como abierta.
