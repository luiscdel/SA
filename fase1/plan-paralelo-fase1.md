# Plan de desarrollo en paralelo: Ticketera Fase 1

**Reemplaza** las secciones de reparto, bloques y cronograma de `plan-ticketera-fase1.md`. Las demás secciones del plan anterior (checklist de calificación, riesgos, referencia técnica) siguen vigentes, igual que los ADRs, `AGENTS.md` y los contratos del Bloque 0.

**Objetivo:** que los tres trabajen a la vez desde el primer día, sin que nadie espere a otro, y que las piezas encajen en puntos de integración planificados.

---

## 1. Cómo se logra el trabajo en paralelo

El plan anterior repartía por **capa** (plataforma, aplicación, operación). Eso obliga a esperar: la capa de aplicación necesita la de plataforma, y la de operación necesita las dos. Este plan reparte por **carril**, donde cada carril es dueño de módulos completos, y usa cuatro mecanismos para que los carriles no se bloqueen entre sí:

1. **Contratos primero.** Los `.proto`, los `.avsc` y las máquinas de estado ya están definidos (Bloque 0). Nadie inventa un formato en medio del camino.
2. **Interfaces congeladas al inicio (Etapa 0).** Antes de separarse, los tres escriben juntos los **puertos** (interfaces de Go) que cruzan carriles y quién los implementa. A partir de ahí, cada quien programa contra la interfaz, no contra el código del otro.
3. **Dobles de prueba entregados junto con la interfaz.** Quien define un puerto entrega, en la misma PR, una implementación falsa en memoria. Lo más importante es un **bus de eventos en memoria** que sustituye a Kafka: con él, la Saga se puede desarrollar y probar sin esperar el outbox real.
4. **Puntos de integración fijos (gates).** El trabajo se junta en momentos acordados (G0 a G4), con una prueba concreta que debe pasar, no "cuando esté listo".

---

## 2. Carriles y propietarios

Cada carril es **dueño de directorios**, de modo que casi no haya conflictos de merge.

### Carril A: Plataforma y mensajería
Todo lo que mueve eventos y mantiene el sistema en pie.

| Responsabilidad | Directorios que le pertenecen |
|---|---|
| Docker, Compose, init de tópicos y esquemas, Keycloak (realm) | `Dockerfile`, `docker-compose.yml`, `deploy/`, `bd-conf/`, `keycloak/` |
| Repo, Makefile, CI, linter de arquitectura, CODEOWNERS | `Makefile`, `.github/`, `.golangci.yml` |
| Infraestructura transversal | `internal/compartido/{config,logger,correlacion,tx,errores}` |
| **Outbox** (tabla, publicador con Avro y Schema Registry) | `internal/compartido/outbox`, `migrations/_plantillas/` |
| **Consumidor Kafka** (grupos, commit tras procesar, reintentos, DLQ) e **idempotencia** (Redis + `eventos_procesados`) | `internal/compartido/consumidor`, `internal/compartido/eventbus` |
| Scripts de caos y hoja de troubleshooting | `scripts/caos/`, `docs/troubleshooting.md` |

### Carril B: Núcleo transaccional (Catálogo, Inventario, Órdenes)
La parte donde se juegan el aforo, la concurrencia y el estado de la compra.

| Responsabilidad | Directorios que le pertenecen |
|---|---|
| Módulos completos | `internal/catalogo/`, `internal/inventario/`, `internal/ordenes/` (dominio, aplicación, adaptadores Postgres y Kafka) |
| Migraciones | `migrations/{catalogo,inventario,ordenes}/` |
| Anti-sobreventa, expiración de reservas | dentro de `internal/inventario/` |
| Script de las 200 solicitudes | `scripts/carga_concurrente/` |

### Carril C: Borde de la API, Pagos y Notificaciones
Todo lo que el comprador toca y los módulos periféricos de la Saga.

| Responsabilidad | Directorios que le pertenecen |
|---|---|
| Servidor gRPC, interceptores, autenticación y roles | `cmd/monolito/` (servidor), `internal/compartido/auth/` |
| **Adaptadores gRPC de todos los módulos** (traducen Protobuf a casos de uso) | `internal/*/adaptadores/grpc/` |
| RPC internos por `bufconn` (Órdenes hacia Inventario y Catálogo) | `internal/compartido/internogrpc/` |
| Módulos completos | `internal/pagos/`, `internal/notificaciones/` |
| Migraciones | `migrations/{pagos,notificaciones}/` |
| Pruebas e2e, tokens y colección de llamadas | `test/e2e/`, `scripts/tokens.sh`, `docs/colecciones/` |

### Directorios compartidos (los tres aprueban)
`proto/`, `schemas/avro/`, `docs/adr/`, `docs/contratos.md`, `docs/estados-y-saga.md`, `AGENTS.md`. Un cambio aquí es un cambio de contrato: PR con la aprobación de los tres.

### Cómo evitar el único punto de conflicto: `cmd/monolito/main.go`
Es la raíz de composición y los tres la tocarían. Para evitarlo, cada carril escribe su **propio archivo de cableado** y `main.go` queda casi fijo:

```
cmd/monolito/
├── main.go            # arranca, lee config, llama a las tres funciones de abajo (casi no cambia)
├── cableado_a.go      # Carril A: logger, DB, Kafka, Redis, outbox, consumidores
├── cableado_b.go      # Carril B: catálogo, inventario, órdenes
└── cableado_c.go      # Carril C: pagos, notificaciones, servidor gRPC
```

---

## 3. Carga equilibrada

| Carril | Mayor esfuerzo en | Menor esfuerzo en |
|---|---|---|
| A | Etapa 1 y 2 (outbox y consumidor son la ruta crítica) | Etapa 3 (aplica lo construido) |
| B | Etapa 1 y 2 (aforo, expiración, carga) | Etapa 4 |
| C | Etapa 1 y 3 (gRPC y autenticación al inicio, Pagos y e2e después) | Etapa 2 |

Cuando un carril termina antes, ayuda con el **backlog de apoyo** de la sección 8.

---

## 4. Etapa 0: Arranque conjunto (los tres, 1 a 2 días)

Es la única etapa donde trabajan juntos. Todo lo demás depende de que esté bien hecha.

| # | Tarea | Quién | Entregable |
|---|---|---|---|
| 0.1 | Cerrar las decisiones abiertas: ADR-0004 (arranque de la Saga), ADR-0016 (pago tardío), ADR-0017 (monto de la orden) | Todos | ADRs en estado `Aceptado` |
| 0.2 | Crear el repo: `go mod init`, estructura de carpetas, `buf generate`, Makefile, CI con lint y pruebas, CODEOWNERS | A | `make lint` y `make test` corren en verde sobre código vacío |
| 0.3 | Levantar la infraestructura con el Compose ya preparado | A | `docker compose up` deja Postgres, Kafka, Schema Registry, Redis y Keycloak sanos y con tópicos y esquemas creados |
| 0.4 | Escribir los **puertos transversales** y sus dobles: `Tx`, `PublicadorEventos`, `ManejadorEvento`, bus de eventos en memoria | A | Interfaces en `internal/compartido/` y `eventbus/memoria` |
| 0.5 | Escribir las **interfaces de casos de uso** de Catálogo, Inventario y Órdenes que consumirá la API gRPC (por ejemplo `ReservarCupo`, `ObtenerDisponibilidad`, `ListarEventos`, `CrearOrden`, `ConsultarOrden`, `ObtenerReserva`, `ObtenerZona`) | B | Archivos `aplicacion/casos_uso.go` con firmas, errores de dominio y una implementación falsa de cada una |
| 0.6 | Escribir los **puertos de Pagos y Notificaciones** (`PasarelaPago`, generador de boleto) y los eventos como structs de Go a partir de los `.avsc` | C | Interfaces y structs de eventos compilando |
| 0.7 | Revisión cruzada de todas las interfaces | Todos | Cada uno firmó que puede programar contra ellas |

### Gate G0: "interfaces congeladas"
- [ ] `go build ./...` y `make lint` en verde.
- [ ] `docker compose up` sano, con tópicos y esquemas creados.
- [ ] Cada interfaz que cruza carriles tiene su doble en memoria.
- [ ] Desde aquí, cambiar una interfaz exige avisar al carril que la usa.

---

## 5. Etapas 1 a 4: trabajo en paralelo

Después de G0, cada carril avanza solo hasta el siguiente gate. **Nadie depende de código real de otro carril; todos usan los dobles.**

### Etapa 1: Cada uno construye su parte aislada

| Carril | Tareas | Prueba de cierre |
|---|---|---|
| **A** | **A1** Librerías transversales reales: configuración, logger JSON, correlación (contexto, metadata gRPC, headers Kafka), mapeo de errores a códigos gRPC. *Publicarlas primero, porque los demás las importan.* **A2** Plantilla SQL de `outbox` y `eventos_procesados`. **A3** Publicador de outbox (lee con `SKIP LOCKED`, serializa Avro con Schema Registry, publica con key y headers, marca tras el ack, backoff). **A4** Consumidor Kafka (grupo por módulo, commit tras procesar, reintentos, DLQ). **A5** Middleware de idempotencia (Redis y `eventos_procesados` en la misma transacción) | Pruebas de integración con `testcontainers`: un evento escrito en outbox llega a Kafka y se procesa una sola vez, también con Redis vacío |
| **B** | **B1** Migraciones de `catalogo` e `inventario`. **B2** Dominio de Inventario (`ZonaAforo`, `Reserva`, transiciones inválidas rechazadas). **B3** Repositorio Postgres y `ReservarCupo` con el UPDATE atómico condicional. **B4** Catálogo con datos semilla (2 eventos, 3 zonas cada uno, una zona de capacidad 1). **B5** Script de carga que llama al caso de uso directamente | Pruebas unitarias del dominio y script con 200 goroutines contra el caso de uso: capacidad 1 → 1 éxito, capacidad N → N éxitos |
| **C** | **C1** Servidor gRPC con health check e interceptores (correlación, logging, autenticación con JWKS, autorización por rol). **C2** Adaptadores gRPC de los 5 RPC contra los casos de uso **falsos** de B. **C3** Pagos: dominio, simulador con fallas deterministas, caso de uso `ProcesarPago` y pruebas. **C4** Notificaciones: dominio del boleto, generación del QR, `EmitirBoleto` y pruebas. **C5** `tokens.sh` | Llamadas con `grpcurl` y tokens reales de Keycloak: cada rol obtiene lo que le corresponde y los errores son `UNAUTHENTICATED` o `PERMISSION_DENIED` según el caso |

### Gate G1: "reservar por gRPC con cero sobreventa"
Se hace en una sesión conjunta (medio día):
1. C cambia los casos de uso falsos de B por los reales en `cableado_c.go`.
2. A conecta Postgres, logger y correlación en `cableado_a.go`.
3. Prueba: un comprador autenticado lista eventos, ve disponibilidad y reserva por gRPC; el script de 200 solicitudes pasa **a través de gRPC**.

- [ ] Un caso de cada rol con token real de Keycloak.
- [ ] 200 solicitudes: exactamente N éxitos y el resto `RESOURCE_EXHAUSTED`, nunca `INTERNAL`.

### Etapa 2: Eventos reales y expiración

| Carril | Tareas | Prueba de cierre |
|---|---|---|
| **A** | **A6** Integrar el outbox en las transacciones de Inventario junto con B (pareja). **A7** Propagar `correlation_id` de gRPC a outbox y a headers de Kafka. **A8** Health check ampliado (Postgres, Redis, Kafka) | `ReservaCreada` aparece en Kafka con su `correlation_id` |
| **B** | **B6** Job de expiración con `SKIP LOCKED` que publica `ReservaExpirada`. **B7** Migraciones y dominio de Órdenes (`CrearOrden`, estados). **B8** Repetir la carga 20 veces seguidas | Con TTL de 20 s: reserva, espera, aforo liberado y evento publicado una sola vez |
| **C** | **C6** Adaptadores gRPC internos (`bufconn`) para que Órdenes consulte Inventario y Catálogo (ADR-0017). **C7** Consumidores de Pagos (`OrdenCreada`) y de Notificaciones (`PagoAprobado`), probados con el **bus en memoria** | Con el bus en memoria: `OrdenCreada` produce `PagoAprobado` o `PagoRechazado`, y `PagoAprobado` produce `BoletoEmitido` |

### Gate G2: "eventos reales por Kafka"
- [ ] `ReservaCreada` y `ReservaExpirada` salen por outbox hacia Kafka, validados contra Schema Registry.
- [ ] Kafka detenido durante reservas: al volver se publican todos los eventos, sin pérdida.
- [ ] El script de carga pasa 20 veces seguidas, ahora con outbox activo.

### Etapa 3: Saga completa

| Carril | Tareas | Prueba de cierre |
|---|---|---|
| **A** | **A9** Aplicar el consumidor con idempotencia en todos los módulos (hoy lo usan solo los de prueba). **A10** Scripts de caos: detener Kafka, vaciar Redis, ráfaga. **A11** Primer borrador de `docs/troubleshooting.md` | Reenviar un evento 10 veces produce un solo efecto, con Redis vaciado |
| **B** | **B9** Consumidores de Inventario (`PagoAprobado` confirma, `PagoRechazado` compensa) y de Órdenes (`PagoAprobado`, `PagoRechazado`, `BoletoEmitido`, `ReservaExpirada`) con la tabla de la sección 4 de `estados-y-saga.md`. **B10** `CrearOrden` y `ConsultarOrden` reales | Pruebas de dominio de cada fila de esa tabla, incluidos duplicados y eventos adelantados |
| **C** | **C8** Cableado de los consumidores de Pagos y Notificaciones al Kafka real. **C9** Pruebas e2e: flujo feliz, rechazo con compensación, expiración. **C10** Colección de llamadas documentada | Los tres escenarios e2e pasan y `ConsultarOrden` muestra cada estado |

### Gate G3: "compra completa de punta a punta"
- [ ] Flujo feliz hasta `BoletoEmitido` y orden `COMPLETADA`.
- [ ] Tarjeta terminada en `0000`: orden `RECHAZADA` y aforo restaurado.
- [ ] Reserva expirada: orden `CANCELADA`.
- [ ] Buscando un `correlation_id` en los logs se ve la compra completa.

### Etapa 4: Endurecimiento y ensayo

| Carril | Tareas |
|---|---|
| **A** | Guion de caos final, `docker compose down -v && docker compose up` en una máquina limpia, README de arranque |
| **B** | Casos límite de aforo, pago tardío (ADR-0016), revisión de rendimiento de la carga |
| **C** | Pruebas e2e repetidas, diagramas finales, tabla de roles y usuarios de prueba |

### Gate G4: "listo para calificar"
Checklist final de `plan-ticketera-fase1.md` completo, más dos simulacros con el guion de caos y **rotación de explicación**: cada integrante explica el carril de otro.

---

## 6. Mapa de dependencias

```mermaid
flowchart LR
    G0([G0 Interfaces congeladas])
    subgraph A[Carril A]
      A1[Librerías transversales] --> A3[Outbox publicador]
      A1 --> A4[Consumidor Kafka]
      A4 --> A5[Idempotencia]
    end
    subgraph B[Carril B]
      B1[Dominio y Postgres Inventario] --> B5[Script de carga]
      B1 --> B6[Expiración]
      B6 --> B9[Consumidores Saga]
    end
    subgraph C[Carril C]
      C1[gRPC y autenticación] --> C2[Adaptadores gRPC]
      C3[Pagos] --> C7[Consumidores Pagos y Notif.]
    end
    G0 --> A1
    G0 --> B1
    G0 --> C1
    G0 --> C3
    B5 --> G1([G1 Reservar por gRPC])
    C2 --> G1
    A1 --> G1
    G1 --> G2([G2 Eventos por Kafka])
    A3 --> G2
    B6 --> G2
    G2 --> G3([G3 Compra completa])
    A5 --> G3
    B9 --> G3
    C7 --> G3
    G3 --> G4([G4 Listo para calificar])
```

**Ruta crítica:** A1 → A3/A4 → G2 → G3. Si el carril A se retrasa, bloquea la Saga real; por eso A publica las librerías antes que todo lo demás, y B y C avanzan mientras tanto con el bus en memoria.

---

## 7. Reglas de colaboración

### Git
- **Una rama corta por tarea** (`a/outbox-publicador`, `b/expiracion-reservas`), que vive uno o dos días, no semanas.
- **`main` siempre compila y pasa `make lint` y `make test`.** La CI bloquea el merge si no.
- **Cada PR lo revisa otra persona**, con rotación: A revisa a B, B revisa a C, C revisa a A, y se rota en cada etapa. Así todos conocen el código de los demás sin una sesión extra.
- **Plazo de revisión:** un PR espera menos de medio día. Una revisión lenta es la forma más común de bloquear a un compañero.
- **`CODEOWNERS`** refleja la sección 2. Los cambios en directorios compartidos piden aprobación de los tres.
- **Conflictos en `go.mod`/`go.sum`:** se resuelven con `go mod tidy` después del merge, nunca a mano.

### Comunicación
- **Reunión diaria de 15 minutos:** qué terminé, qué hago hoy, qué necesito de otro carril.
- **Tablero** con una columna "Bloqueado" y la regla: si alguien lleva más de medio día esperando algo, se resuelve ese día.
- **Cambio de interfaz o de contrato:** se avisa **antes** de hacerlo, con una PR pequeña que solo cambia eso.

### Reglas para no bloquearse
1. Programa contra la **interfaz**, no contra la implementación del otro.
2. Si necesitas algo que no existe, **usa o escribe el doble** y sigue; no esperes.
3. Quien define una interfaz entrega su doble **en la misma PR**.
4. Lo que otros importan se publica **primero** (por eso A1 va antes que A3).
5. Las integraciones se hacen en los **gates**, juntos, no cada quien por su lado.

---

## 8. Backlog de apoyo (para quien termine antes)

| Prioridad | Tarea | Mejor candidato |
|---|---|---|
| 🟠 | Pruebas de integración con `testcontainers` para los repositorios | Quien terminó su carril |
| 🟠 | Ensayo de caos adelantado: simular los 4 escenarios del auxiliar | A, con apoyo de quien esté libre |
| 🟡 | Diagramas finales de la Saga y de capas hexagonales | C |
| 🟡 | Limpieza de filas publicadas en la tabla outbox | A |
| 🟡 | Endurecer la validación de entradas de los 5 RPC (rangos, UUID) | C |
| 🟢 | Documentar la colección de llamadas con `grpcurl` | C |

---

## 9. Definición de "terminado" por carril

- **Todos:** compila, pasa el linter de arquitectura, pruebas unitarias del dominio, PR revisado por otra persona, nada de secretos en el código.
- **A:** la prueba de integración demuestra que un evento publicado llega una sola vez, con Redis vaciado y tras reiniciar Kafka.
- **B:** el script de carga pasa 20 veces seguidas; cada transición inválida del dominio tiene prueba.
- **C:** cada RPC tiene prueba con token de cada rol y con token inválido; los tres escenarios e2e pasan.

---

## 10. Resumen: qué puede hacer cada uno desde el primer día

| Persona | Primera semana de trabajo sin esperar a nadie |
|---|---|
| **A** | Librerías transversales, plantilla de outbox, publicador y consumidor Kafka, probados con `testcontainers` |
| **B** | Dominio de Inventario, migraciones, UPDATE atómico, Catálogo con datos semilla y el script de carga contra el caso de uso |
| **C** | Servidor gRPC con autenticación real, adaptadores contra casos de uso falsos, módulo Pagos y módulo Notificaciones con QR |

Los tres tienen trabajo útil desde el primer día; el primer punto de espera real es G1, y para entonces cada uno habrá entregado algo demostrable.
